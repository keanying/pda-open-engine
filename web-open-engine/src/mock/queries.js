/**
[INPUT]: 工作区选择的字段、度量、条件与页面。。
[OUTPUT]: 在固定订单样例上过滤、分组和聚合。。
[POS]: PDQ 的本地查询实现，不解释用户 SQL。。
[PROTOCOL]: Update this header on change, then check AGENTS.md
*/
const samples=[
 ['SH001','上海','小程序',230,10],['SH001','上海','线下',320,20],
 ['HZ014','杭州','小程序',580,30],['NJ007','南京','线下',1230,50]
].map(([store_id,city,channel,pay_amount,coupon_amt],i)=>({
 order_id:100+i,store_id,city,channel,pay_amount,coupon_amt,phone:'138****2218',pay_date:'2025-06-1'+(5+i%2)
}))
const compare={
 '=':(a,b)=>a===b,'!=':(a,b)=>a!==b,'>':(a,b)=>a>b,'<':(a,b)=>a<b,'>=':(a,b)=>a>=b,'<=':(a,b)=>a<=b
}
function matches(row,group){
 return group.rules[group.logic==='AND'?'every':'some'](({field,op,value})=>{
  const v=row[field]
  return compare[op](v,typeof v==='number'?Number(value):value)
 })
}
function measure(rows,{field,op}){
 const values=rows.map(r=>r[field])
 const total=values.reduce((a,b)=>a+b,0)
 return {求和:total,计数:values.length,去重计数:new Set(values).size,平均:total/values.length}[op]
}
const fields={城市:'city',渠道:'channel',门店:'store_id',支付日期:'pay_date'}
export function preview(page,ui){
 if(page==='aggregate'){
  if(!ui.measures.length)throw Error('请添加度量')
  return ui.measures.map(m=>({字段:m.field,计算方式:m.op,结果:measure(samples,m)}))
 }
 const rows=samples.filter(r=>ui.filters.every(g=>matches(r,g)))
 if(page==='modelQuery'){
  if(!ui.columns.length)throw Error('请选择模型字段')
  return rows.map(row=>Object.fromEntries(ui.columns.map(k=>[k,row[k]])))
 }
 const dims=page==='preview'?[ui.previewDim||'城市']:page==='visual'?ui.dimensions:['门店','支付日期']
 const approved=ui.records.some(r=>r.name==='支付金额合计'&&r.kind==='权限申请'&&r.status==='已通过'&&r.detail.includes('查询'))
 const metrics=ui.metrics.filter(m=>approved||!['支付金额合计','客单价'].includes(m))
 if(ui.metrics.length&&!metrics.length)throw Error('当前指标需要查询授权，请先申请')
 if(!ui.metrics.length)throw Error('请至少选择一个指标')
 const groups=new Map()
 for(const row of rows){
  const key=JSON.stringify(dims.map(d=>row[fields[d]]))
  if(!groups.has(key))groups.set(key,[])
  groups.get(key).push(row)
 }
 return Array.from(groups.values(),group=>{
  const values=dims.map(d=>[d,group[0][fields[d]]])
  for(const name of metrics){
   const sum=measure(group,{field:'pay_amount',op:'求和'})
   values.push([name,name==='客单价'?sum/group.length:name.includes('金额')?sum:group.length])
  }
  return Object.fromEntries(values)
 })
}
