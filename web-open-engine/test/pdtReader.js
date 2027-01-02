/**
 * [INPUT]: 本机独立分析师、日成交或 AI 筛选后的成交标签、只读样本模型及城市行限制。
 * [OUTPUT]: 验证单项授权与血缘。问数与直接查询只返回指定城市。收回权限后复查原会话与新登录。
 * [POS]: 专用账号默认没有数据。仅在回归期间授权一个标签，退出前回收，复用既有的本机凭据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {existsSync,readFileSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {request} from 'playwright-core'
import {client,work,baseURL} from './starrocksClient.js'
import {daily,gap,model,sample,precision} from './pdtFixture.js'

const id='pdt_it_reader',name='PDT 联调 · 城市分析师',role='analyst'
const file=join(work,id+'.local')
const accounts='pdg/session/accounts'
const route='pdq/metrics/query'

export async function verifyReader(api,tag=daily,{ask=false}={}){
  const data={models:[model.code],tags:[tag.code],rows:{[model.code]:{field:'city',values:['昆明']}}}
  const query={metrics:[tag.code],group:['city']}
  const current=(await api.admin('GET',accounts)).find(u=>u.id===id)
  if(!existsSync(file)){
    assert.ok(!current,'同名账号缺少本机专用凭据')
    writeFileSync(file,randomBytes(22).toString('hex'),{flag:'wx',mode:0o600})
  }
  const password=readFileSync(file,'utf8').trim()
  const user=current||await api.admin('POST',accounts,{id,name,password,role})
  assert.ok(user.managed&&user.name===name&&user.roles.join()===role)
  assert.deepEqual(user.modules,['PDT','PDQ'])
  assert.ok(!user.data.allModels&&!user.data.models?.length&&!user.data.allTags&&!user.data.tags?.length&&!user.data.export&&!user.data.dlc,'专用账号授权已变更')
  const update=(revision,scope)=>api.admin('PUT',accounts+'/'+id,{revision,roles:[role],modules:user.modules,data:scope})
  const ctx=await request.newContext()
  const call=client(ctx)
  const login=()=>call('POST','pdg/session',{id,password})
  const trace=(code,status=200,kind='metric')=>call('POST','pdt/metrics/lineage',{kind,code},{status})
  const question='查看'+tag.name
  const selected={kind:'metric',code:tag.code,versions:{[tag.code]:1}}
  const propose=(status=200)=>call('POST','pdq/metrics/assist',{chat:true,question,selected},{status})
  const denied=async()=>{
    await call('POST',route,{query},{status:403})
    await trace(tag.code,403)
    await trace(model.code,403,'model')
    if(ask)await propose(403)
  }
  try{
    await login()
    await denied()
    const allowed=await update(user.revision,data)
    try{
      await login()
      const {catalog,user:reader}=await call('GET','pdg/session')
      assert.equal(catalog.tags[tag.code],tag.name)
      assert.deepEqual(reader.data.tags,[tag.code])
      const book=await call('GET','pdt/metrics')
      assert.deepEqual(book.metrics.map(x=>x.code),[tag.code])
      const view=await trace(tag.code)
      assert.deepEqual(view.downstream,[])
      assert.deepEqual(view.definition.filters||[],tag.filters||[])
      assert.equal(view.upstream[0].code,model.code)
      const lookup=await trace(model.code,200,'model')
      assert.deepEqual(lookup.downstream.map(n=>n.code),[tag.code])
      await trace(gap.code,403)
      const result=await call('POST',route,{query},precision)
      assert.deepEqual(result.data,[{city:'昆明',[tag.code]:sample}])
      if(ask){
        const {query:plan,steps,draft}=await propose()
        assert.deepEqual(plan.metrics,[tag.code])
        assert.doesNotMatch([draft,...steps].join('\n'),/昆明|贵阳|安顺/,'授权行范围不能写入计算说明或草稿')
        const total=await call('POST',route,{query:plan},precision)
        assert.deepEqual(total.data,[{[tag.code]:sample}])
        const follow=await call('POST','pdq/metrics/assist',{
          chat:true,question:'按城市和月份分组，再加上月度计划',history:[question],previous:{query:plan}
        })
        assert.deepEqual(Object.keys(follow),['ask'])
        assert.doesNotMatch(follow.ask,/budget|month_plan|月度计划/)
      }
      await call('POST',route,{query:{metrics:[tag.code,'budget'],group:[]}},{status:403})
      await call('POST',route,{query:{metrics:[gap.code],group:[]}},{status:403})
      await call('POST','pdt/metrics/assist',{model:model.code,question:'合计'},{status:403})
    }finally{
      await update(allowed.revision,user.data)
    }
    const after=await ctx.post(baseURL+'/api/'+route,{headers:{'X-PDA-Environment':'dev'},data:{query},maxRedirects:0})
    assert.ok([401,403].includes(after.status()),'旧会话在回收权限后仍能读取数据')
    await login()
    await denied()
    assert.equal((await call('GET','pdt/metrics')).metrics.length,0)
    console.log('PDS 单项授权、字段血缘过滤、昆明行限制、公式越权、回收及旧会话复核通过')
  }finally{
    await ctx.dispose()
  }
}
