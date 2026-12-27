/**
 * [INPUT]: PDD 请求参数定义、请求体或查询参数、可选的模型样例值。
 * [OUTPUT]: 参数树复制、定义检查、逐项校验、字段过滤、示例值、文档路径和 OpenAPI 结构。
 * [POS]: 编辑、调试、详情和文档共用一套定义。只处理参数，不访问存储或执行查询。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const PARAM_TYPES=['string','number','bool']
export const ITEM_TYPES=[...PARAM_TYPES,'object']
export const isObjectParam=p=>p.type==='object'||(p.type==='array'&&p.itemType==='object')
export const newParam=()=>({name:'',type:'string',nullable:true,desc:'',field:'',op:'='})
const childPath=(p,name)=>name+(p.type==='array'?'[]':'')+'.'
const read=(object,key)=>object!=null&&Object.hasOwn(object,key)?object[key]:undefined

// 只复制当前类型生效的结构。编辑期间切换类型再切回，未保存的子参数仍在原表单中。
export function copyParams(params){
 return params.map(p=>{
  const copy={name:p.name.trim(),type:p.type,nullable:!!p.nullable,desc:p.desc||''}
  // 旧数组没有元素类型，继续接受原有 JSON 数组。
  if(p.type==='array'&&p.itemType)copy.itemType=p.itemType
  if(isObjectParam(p))copy.children=copyParams(p.children||[])
  else{
   copy.field=p.field||''
   copy.op=p.type==='array'&&p.op!=='!='?'=':p.op||'='
  }
  return copy
 })
}

export function paramError(params,{method,reserved=[],fields},prefix=''){
 const seen=new Set()
 for(const [i,p] of params.entries()){
  const name=p.name.trim(),path=prefix+name
  if(!name)return '请填写'+(prefix?'「'+prefix.slice(0,-1)+'」下':'')+'第 '+(i+1)+' 个参数名'
  if(!/^[A-Za-z_]\w*$/.test(name))return '参数 '+path+' 只能用字母、数字和下划线，且不能以数字开头'
  if(!prefix&&reserved.includes(name))return '参数 '+name+' 与默认参数重名'
  if(seen.has(name))return '参数 '+path+' 重复，请修改同级参数名'
  seen.add(name)
  if(method==='GET'&&!PARAM_TYPES.includes(p.type))return '参数 '+path+' 是复杂类型，请使用 POST 或改为简单类型'
  if(p.type==='array'&&p.itemType&&!ITEM_TYPES.includes(p.itemType))return '请选择 '+path+' 的元素类型'
  if(isObjectParam(p)){
   const error=paramError(p.children||[],{method,fields},childPath(p,path))
   if(error)return error
  }else if(p.field&&fields&&!fields.includes(p.field))return '参数 '+path+' 的映射字段 '+p.field+' 已不存在，请重新选择'
 }
 return ''
}

const isBlank=v=>v==null||typeof v==='string'&&!v.trim()
function typeOk(type,value,query){
 switch(type){
  case 'array':return Array.isArray(value)
  case 'object':return value!==null&&typeof value==='object'&&!Array.isArray(value)
  case 'number':return Number.isFinite(value)||query&&typeof value==='string'&&/^-?\d+(\.\d+)?$/.test(value)
  case 'bool':return typeof value==='boolean'||query&&(value==='true'||value==='false')
  case 'string':return typeof value==='string'
  default:return false
 }
}
const wrongType=(path,type)=>({code:4002,msg:'参数 '+path+' 应为 '+type})
export function validateArgs(params,args,method,prefix=''){
 const query=method==='GET'
 for(const p of params){
  const v=read(args,p.name),path=prefix+p.name
  if(!p.nullable&&(isBlank(v)||(p.type==='array'&&Array.isArray(v)&&!v.length))){
   return {code:4001,msg:'参数 '+path+' 不能为空'}
  }
  if(v==null||query&&v==='')continue
  if(!typeOk(p.type,v,query))return wrongType(path,p.type)
  if(p.type==='object'){
   const error=validateArgs(p.children||[],v,method,path+'.')
   if(error)return error
  }else if(p.type==='array'&&p.itemType){
   for(const [i,item] of v.entries()){
    const at=path+'['+i+']'
    if(!typeOk(p.itemType,item,false))return wrongType(at,p.itemType)
    if(p.itemType==='object'){
     const error=validateArgs(p.children||[],item,method,at+'.')
     if(error)return error
    }
   }
  }
 }
 return null
}

// 对象内各条件同时匹配。对象数组按整组匹配，不能把不同元素的字段拼成一组。
const numeric=v=>Number(String(v).replace(/,/g,''))
function compare(x,op,v){
 if(x==null)return false
 const same=typeof v==='number'?x!==''&&numeric(x)===v:String(x)===String(v)
 if(op==='=')return same
 if(op==='!=')return !same
 const a=numeric(x),b=numeric(v)
 return {'>=':a>=b,'<=':a<=b,'>':a>b,'<':a<b}[op]
}
function condition(p,value){
 if(isBlank(value))return null
 if(isObjectParam(p)){
  const items=p.type==='array'?value:[value]
  const groups=items.map(item=>paramFilter(p.children||[],item)).filter(Boolean)
  return groups.length?row=>groups.some(matches=>matches(row)):null
 }
 if(!p.field)return null
 if(Array.isArray(value)){
  if(!value.length)return null
  return row=>value.some(item=>compare(row[p.field],'=',item))!==(p.op==='!=')
 }
 return row=>compare(row[p.field],p.op||'=',value)
}
export function paramFilter(params,args){
 const filters=params.map(p=>condition(p,read(args,p.name))).filter(Boolean)
 return filters.length?row=>filters.every(matches=>matches(row)):null
}

// 文档展开为字段路径。调试示例和 OpenAPI 则保留原始 JSON 层级。
export function paramRows(params,prefix=''){
 return params.flatMap(p=>{
  const path=prefix+p.name
  const label=p.type==='array'&&p.itemType?'array<'+p.itemType+'>':p.type
  const row={...p,path,label}
  return isObjectParam(p)?[row,...paramRows(p.children||[],childPath(p,path))]:[row]
 })
}
export function sampleParams(params,hints={}){
 return Object.fromEntries(params.map(p=>{
  const value=read(hints,p.field)
  if(isObjectParam(p)){
   const obj=sampleParams(p.children||[],hints)
   return [p.name,p.type==='array'?[obj]:obj]
  }
  const type=p.type==='array'?p.itemType:p.type
  let values
  if(type==='number')values=!isBlank(value)&&Number.isFinite(numeric(value))?[numeric(value)]:[1,2,3]
  else if(type==='bool')values=[true,false]
  else if(!isBlank(value))values=[String(value)]
  else if(p.name==='payStatus')values=['SUCCESS','REFUND']
  else values=['A','B']
  return [p.name,p.type==='array'?values:values[0]]
 }))
}
const openType=t=>t==='bool'?'boolean':t
export function objectSchema(params){
 const properties=Object.fromEntries(params.map(p=>{
  const schema={type:openType(p.type),nullable:!!p.nullable,description:p.desc||''}
  if(p.type==='object')Object.assign(schema,objectSchema(p.children||[]))
  if(p.type==='array'){
   schema.items=p.itemType==='object'?objectSchema(p.children||[]):p.itemType?{type:openType(p.itemType)}:{}
  }
  return [p.name,schema]
 }))
 const required=params.filter(p=>!p.nullable).map(p=>p.name)
 return {type:'object',properties,...(required.length?{required}:{})}
}
