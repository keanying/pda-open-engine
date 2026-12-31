/**
 * [INPUT]: 服务端 execution 配置和公共变量读取器。
 * [OUTPUT]: Config.Bind 绑定云端参数。Config 提供环境顺序、默认执行端与分环境配置。Connect 只构造显式启用的 DLC 客户端。Routes 限定可信网关入口。
 * [POS]: PDG 与 PDQ 共用配置边界。浏览器只接收运行模式和本地标识。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"

	tc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	dlc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dlc/v20210125"

	"pda-open-engine/backend/common-open-engine/config"
)

type Config struct {
	Stages map[string]Stage
	PDG    struct {
		Oceanus      OceanusOptions
		Environments []string
		Runtime      string
		Mode         string
		Scheduler    bool
		Scope        string `yaml:"scheduler_scope"`
		Timezone     string
		DLC          Options
	}
	PDQ struct {
		Mode      string
		MaxRows   int `yaml:"max_rows"`
		Timeout   int `yaml:"timeout_seconds"`
		Retention int `yaml:"ttl_minutes"`
		DLC       Options
	}
}

// 每个任务固定绑定一个已创建的 Oceanus 作业，前端不传云端作业标识。
type OceanusOptions struct {
	Env         config.Environment `yaml:"-" json:"-"`
	Enabled     bool
	Environment string
	Region      string
	Workspace   string `yaml:"workspace_id"`
	IDEnv       string `yaml:"secret_id_env"`
	SecretEnv   string `yaml:"secret_key_env"`
	TokenEnv    string `yaml:"token_env"`
	Jobs        map[string]OceanusJob
}

type OceanusJob struct {
	ID              string `yaml:"job_id"`
	Parallelism     uint64
	Metadata        string
	Resource        string `yaml:"resource_id"`
	ResourceVersion int64  `yaml:"resource_version"`
}

type Options struct {
	Env           config.Environment `yaml:"-" json:"-"`
	Region        string
	Database      string
	Catalog       string
	Engine        string
	ResourceGroup string `yaml:"resource_group"`
	TaskType      string `yaml:"task_type"`
	IDEnv         string `yaml:"secret_id_env"`
	SecretEnv     string `yaml:"secret_key_env"`
	TokenEnv      string `yaml:"token_env"`
	GatewayEnv    string `yaml:"gateway_key_env"`
}

func (c *Config) Bind(env config.Environment) error {
	if err := env.Expand(&c.PDG.Runtime); err != nil {
		return err
	}
	if err := c.PDG.DLC.bind(env); err != nil {
		return err
	}
	if err := c.PDQ.DLC.bind(env); err != nil {
		return err
	}
	return c.PDG.Oceanus.bind(env)
}

func (o *Options) bind(env config.Environment) error {
	o.Env = env
	return env.Expand(&o.Region, &o.Database, &o.Catalog, &o.Engine, &o.ResourceGroup, &o.TaskType)
}

func (o *OceanusOptions) bind(env config.Environment) error {
	o.Env = env
	return env.Expand(&o.Environment, &o.Region, &o.Workspace)
}

func (o Options) validate() error {
	if o.TaskType != "SQLTask" && o.TaskType != "SparkSQLTask" {
		return errors.New("DLC task_type 需为 SQLTask 或 SparkSQLTask")
	}
	if strings.TrimSpace(o.Region) == "" || strings.TrimSpace(o.Engine) == "" || strings.TrimSpace(o.Database) == "" {
		return errors.New("DLC 需指定地域、计算引擎和数据库")
	}
	if o.ResourceGroup != "" && o.TaskType != "SparkSQLTask" {
		return errors.New("DLC 资源组仅用于 Spark SQL")
	}
	return nil
}

func (o Options) Connect() (*DLC, error) {
	if err := o.validate(); err != nil {
		return nil, err
	}
	id, key, token, gate := o.Env.Get(o.IDEnv), o.Env.Get(o.SecretEnv), o.Env.Get(o.TokenEnv), o.Env.Get(o.GatewayEnv)
	if id == "" || key == "" || (o.TokenEnv != "" && token == "") || len(strings.TrimSpace(gate)) < 32 || gate == id || gate == key || gate == token {
		return nil, errors.New("DLC 缺少有效凭据或独立网关密钥（至少 32 字节）")
	}
	d, err := o.client(id, key, token)
	if err != nil {
		return nil, err
	}
	d.gate = gate
	return d, nil
}

func (o Options) client(id, key, token string) (*DLC, error) {
	p := profile.NewClientProfile()
	p.HttpProfile.ReqTimeout = 10
	p.UnsafeRetryOnConnectionFailure = false
	p.NetworkFailureMaxRetries = 0
	client, err := dlc.NewClient(tc.NewTokenCredential(id, key, token), o.Region, p)
	if err != nil {
		return nil, errors.New("DLC 客户端初始化失败")
	}
	return &DLC{api: client, options: o, poll: time.Second}, nil
}

func (d *DLC) TaskType() string { return d.options.TaskType }

// 云端模式由上游认证网关覆盖这两个头。保护存量的工作区写入口，防止改稿绕开运行授权。
func (d *DLC) Routes(parent *http.ServeMux) *http.ServeMux {
	if d == nil {
		return parent
	}
	guarded := http.NewServeMux()
	parent.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		user := strings.TrimSpace(r.Header.Get("X-PDA-User"))
		if user == "" || len(user) > 128 || d.gate == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-PDA-Gateway-Key")), []byte(d.gate)) != 1 {
			http.Error(w, "需要通过已授权的执行网关访问", http.StatusForbidden)
			return
		}
		r.Header.Del("X-PDA-Gateway-Key")
		guarded.ServeHTTP(w, r)
	})
	return guarded
}
