/**
 * [INPUT]: 当前环境的 API 目录集合、mock 会话与路由。旧本地目录只回退至所属账号和环境。
 * [OUTPUT]: 提供 ui 工作状态、跨页定位的订阅、账号与申请编号、路由跳转、API 目录分组（apiDirs / dirTree）和 startFlow（其他页面发起新建 / 编辑 API 时写入 ui.apiIntent 并跳到 API 目录打开弹窗）。
 * [POS]: 在搜索、查询和申请之间保留用户输入。申请仅传递尚未提交的目标。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {reactive,watch} from 'vue'
import {scoped} from './identity.js'
import {readRecords,writeRecords} from './records.js'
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
 format:'CSV',fields:['门店','支付日期','支付人数','店长手机号'],accessIntent:null,subscriptionTarget:'',accountFocus:'',requestBox:'',requestFocus:'',exportDraft:null,exportReason:'',reason:'',period:'30 日',years:1,operations:['查询'],plainFields:[],exportPlain:[],records:mock.list(),
 // 统一搜索已去掉：搜索落到数据资产（关键词经 ui.keyword 传过去）
 search(){go('catalog')},
 save(data){this.records=mock.save(data)}
})

// API 目录树：目录以路径表示（如「销售服务/门店日报」），map 记录「接口名称 → 目录路径」，按路径与接口分别保存
const treeKey=scoped('pda.apitree')
function readTree(){
 const rows=readRecords('apiDirs',()=>null)
 if(!rows)return null
 return {
  list:rows.filter(row=>row.values[1]==='folder').map(row=>row.values[0]),
  map:Object.fromEntries(rows.filter(row=>row.values[1]==='endpoint').map(({values})=>[values[0],values[2]]))
 }
}
export const apiDirs=reactive(readTree()||{
 list:['销售服务','销售服务/门店日报','会员服务','商品与订单'],
 map:{'门店支付金额日汇总':'销售服务/门店日报','门店销售汇总':'销售服务','会员首单支付':'会员服务','会员积分':'会员服务','商品库存':'商品与订单','订单查询':'商品与订单'},
 ...JSON.parse(localStorage.getItem(treeKey)||'{}')
})
watch(apiDirs,v=>{
 const rows=[
  ...v.list.map((path,i)=>({id:'folder-'+i,values:[path,'folder']})),
  ...Object.entries(v.map).map(([name,path],i)=>({id:'endpoint-'+i,values:[name,'endpoint',path]}))
 ]
 if(!writeRecords('apiDirs',rows))localStorage.setItem(treeKey,JSON.stringify(v))
},{deep:true,flush:'sync'})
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
// 创建 / 编辑 API：统一在 API 目录的弹窗里完成（ApiEditor），这里只记下意图并跳到 API 目录
// source：标签 / 模型 / SQL / 查询方案；asset：引用的资产名；name：编辑的 API 名称
export function startFlow(mode,{source='',name='',asset='',dir=''}={}){
 ui.apiIntent={mode,kind:/SQL|查询/.test(source)?'sql':/模型/.test(source)?'model':'tag',sql:/SQL|查询/.test(source)?ui.sql||'':'',name,asset:asset||ui.asset||'',dir:dir||apiDirs.map[name]||''}
 ui.sql=''
 go('endpoints')
}
