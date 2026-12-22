/**
 * [INPUT]: Mock 接口和 SQL 示例。
 * [OUTPUT]: 提供 ui 工作状态和路由跳转。
 * [POS]: 在搜索、查询和申请之间保留用户输入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {reactive} from 'vue'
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
 format:'CSV',fields:['门店','支付日期','支付人数','店长手机号'],exportReason:'',reason:'',period:'30 日',years:1,operations:['查询'],records:mock.list(),
 search(){go('search')},
 save(data){this.records=mock.save(data)}
})
