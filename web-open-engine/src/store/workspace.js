/**
 * [INPUT]: Mock 接口和 SQL 示例。
 * [OUTPUT]: 提供 ui 工作状态、路由跳转、API 目录分组和 API 创建流程状态（新建逐步推进、编辑自由跳转）。
 * [POS]: 在搜索、查询和申请之间保留用户输入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {reactive,watch} from 'vue'
import {mock} from '../mock/mock'
import sql from '../mock/sample.sql.txt?raw'
export function go(page){location.hash='/'+page}
export const ui=reactive({
 path:"/api/v1/sales/store-summary",filters:[{logic:'AND',rules:[{field:'city',op:'=',value:'上海'}]}],
 columns:['store_id','pay_amount','pay_date'],metrics:['支付金额合计','支付人数'],dimensions:['城市','渠道'],
 measures:[{field:'order_id',op:'计数'},{field:'coupon_amt',op:'求和'}],
 get statement(){
  const clauses=this.filters.map(g=>'('+g.rules.map(r=>r.field+' '+r.op+" '"+r.value.replaceAll("'","''")+"'").join(' '+g.logic+' ')+')')
  return 'SELECT '+(this.columns.join(', ')||'*')+' FROM dwd_order_detail'+(clauses.length?' WHERE '+clauses.join(' AND '):'')
 },
 method:"POST",jump:go,keyword:'',type:'全部',level:'',tag:'全部',recent:'全部',sql,asset:'',
 owner:'',domains:[],access:'全部',applicant:'用户',scope:'华东区 · 全部门店',
 format:'CSV',fields:['门店','支付日期','支付人数','店长手机号'],exportReason:'',reason:'',period:'30 日',years:1,operations:['查询'],plainFields:[],exportPlain:[],records:mock.list(),
 // 统一搜索已去掉：搜索落到数据资产（关键词经 ui.keyword 传过去）
 search(){go('catalog')},
 save(data){this.records=mock.save(data)}
})

// API 创建/编辑流程：新建时按步骤推进，已到达的步骤可回溯修改；编辑已有 API 时可自由跳转任意步骤
// API 目录树：目录以路径表示（如「销售服务/门店日报」），map 记录「接口名称 → 目录路径」，保存在浏览器存储
export const apiDirs=reactive({
 list:['销售服务','销售服务/门店日报','会员服务','商品与订单'],
 map:{'门店支付金额日汇总':'销售服务/门店日报','门店销售汇总':'销售服务','会员首单支付':'会员服务','会员积分':'会员服务','商品库存':'商品与订单','订单查询':'商品与订单'},
 ...JSON.parse(localStorage.getItem('pda.apitree')||'{}')
})
watch(apiDirs,v=>localStorage.setItem('pda.apitree',JSON.stringify(v)),{deep:true})
export const dirParent=path=>path.includes('/')?path.slice(0,path.lastIndexOf('/')):''
export const dirName=path=>path.slice(path.lastIndexOf('/')+1)
// 按树的先序展开目录：[{path,name,depth,kids}]；skip 中的目录不展开子级
export function dirTree(skip=[]){
 const out=[]
 const walk=(parent,depth)=>apiDirs.list.filter(p=>dirParent(p)===parent).forEach(path=>{
  const kids=apiDirs.list.some(p=>dirParent(p)===path)
  out.push({path,name:dirName(path),depth,kids})
  if(!skip.includes(path))walk(path,depth+1)
 })
 walk('',0)
 return out
}
export const steps=[['source','选择来源'],['request','请求配置'],['api','参数编排'],['response','返回配置'],['debug','接口调试'],['release','发布']]
export const flowPages=[...steps.map(([k])=>k),'nested']
export const flow=reactive({mode:'edit',reach:steps.length-1,source:'标签',name:'门店销售汇总接口',dir:'',...JSON.parse(localStorage.getItem('pda.apiflow')||'{}')})
watch(flow,v=>localStorage.setItem('pda.apiflow',JSON.stringify(v)),{deep:true})
// asset：新建时引用的来源资产（从资产、标签或查询方案发起），不传则清空
export function startFlow(mode,{source='',name='',step,asset='',dir=''}={}){
 Object.assign(flow,{mode,reach:mode==='new'?0:steps.length-1,source,name,dir:dir||apiDirs.map[name]||''})
 if(mode==='new')ui.asset=asset
 go(step||(mode==='new'?'source':'request'))
}
