/**
 * [INPUT]: 当前环境的 API 目录集合、登录会话和 navigation 的单次跨模块交接。旧本地目录只回退至所属账号和环境。
 * [OUTPUT]: 提供 ui 工作状态、待打开的模型编码与一次性指标问数意图、PDQ 选中的返回字段和按 API ID 定位的草稿、跨页定位的订阅、账号与申请编号、路由跳转、API 目录分组（apiDirs / dirTree）和 startFlow（其他页面发起新建 / 编辑 API 时写入 ui.apiIntent 并跳到 API 目录打开弹窗）。
 * [POS]: 在搜索、查询和申请之间保留用户输入。申请仅传递尚未提交的目标。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {reactive,watch} from 'vue'
import {navigate,restoreNavigation} from '../router/navigation.js'
import {scoped} from './identity.js'
import {readRecords,writeRecords} from './records.js'
import {mock} from '../mock/mock'
export function go(page){navigate(page,ui)}
export const ui=reactive({
 path:'',filters:[],columns:[],metrics:[],dimensions:[],measures:[],
 get statement(){return this.sql},
 method:"POST",jump:go,keyword:'',type:'全部',level:'',tag:'全部',recent:'全部',sql:'',asset:'',queryModel:'',metricQuestion:null,
 owner:'',domains:[],access:'全部',applicant:'用户',scope:'',
 format:'CSV',fields:[],accessIntent:null,subscriptionTarget:'',accountFocus:'',requestBox:'',requestFocus:'',exportDraft:null,exportReason:'',reason:'',period:'30 日',years:1,operations:['查询'],plainFields:[],exportPlain:[],records:mock.list(),
 // 统一搜索已去掉：搜索落到数据资产（关键词经 ui.keyword 传过去）
 search(){go('catalog')},
 save(data){this.records=mock.save(data)}
})
restoreNavigation(ui)

// API 目录树：目录以路径表示，map 记录「接口名称 → 目录路径」，按路径与接口分别保存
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
 list:[],map:{},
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
export function startFlow(mode,{source='',name='',asset='',dir='',apiId,fields,model,queryId}={}){
 ui.apiIntent={mode,apiId,fields,model,queryId,kind:/SQL|查询/.test(source)?'sql':/模型/.test(source)?'model':'tag',sql:/SQL|查询/.test(source)?ui.sql||'':'',name,asset:asset||ui.asset||'',dir:dir||apiDirs.map[apiId?'api:'+apiId:name]||''}
 ui.sql=''
 go('endpoints')
}
