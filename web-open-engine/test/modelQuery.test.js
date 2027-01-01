/**
 * [INPUT]: PDQ modelQuery 与仅含授权字段的测试目录。
 * [OUTPUT]: 验证模型投影、字段顺序、数字精度、文本常量和筛选排序转 API。
 * [POS]: 纯函数回归。服务端复核授权，真实查询在独立容器验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import {chooseModel, modelQuery, modelTerms} from '../src/modules/pdq/modelQuery.js'

const models = {
  ticket:{name:'门票',fields:['poi','buyer','cents']},
  region:{name:'景区',fields:['poi','city']}
}

test('简单投影按目录排序转为模型 API，切换模型不保留旧列和条件', () => {
  const draft=chooseModel('ticket',models)
  draft.selected=['cents','poi']
  const result=modelQuery(models,draft)
  assert.deepEqual(result.fields,['poi','cents'])
  assert.equal(result.model,'ticket')
  assert.equal(result.sql,'SELECT `poi`, `cents`\nFROM `ticket`')
  assert.equal(modelTerms(models).filter(item=>item.name==='poi').length,1)
  assert.equal(modelTerms(models).find(item=>item.name==='poi').signature,'ticket · region')
  draft.selected.push('unknown')
  assert.match(modelQuery(models,draft).error,/重新选择/)
  assert.ok(modelQuery(models,chooseModel('other',models)).error)
  assert.deepEqual(chooseModel('region',models).selected,['poi','city'])
})

test('带固定筛选或排序的查询转为 SQL，保留前导零、单引号和大额小数', () => {
  const draft=chooseModel('ticket',models)
  draft.selected=['poi','cents']
  draft.filters=[
    {field:'poi',op:'=',type:'text',value:'001'},
    {field:'buyer',op:'!=',type:'text',value:"O'Brien"},
    {field:'cents',op:'>=',type:'number',value:'9007199254740993.17'},
    {field:'cents',op:'IS NOT NULL'}
  ]
  draft.order='cents'
  draft.desc=true
  const result=modelQuery(models,draft)
  assert.equal(result.model,'')
  assert.equal(result.sql,"SELECT `poi`, `cents`\nFROM `ticket`\nWHERE `poi` = '001'\n  AND `buyer` != 'O''Brien'\n  AND `cents` >= 9007199254740993.17\n  AND `cents` IS NOT NULL\nORDER BY `cents` DESC")
  draft.filters=[]
  assert.equal(modelQuery(models,draft).model,'')
  draft.order='buyer'
  assert.match(modelQuery(models,draft).error,/排序字段/)
})

test('非法数字、字段、运算符和未完成的筛选均不生成可执行语句', () => {
  const draft=chooseModel('ticket',models)
  const rule={field:'cents',type:'number',op:'=',value:'0'}
  for(const changes of [{field:'total'},{op:'custom'},{value:''},{value:'10.5.2'},{value:'2e10'},{value:'0'.repeat(40)},{type:'text',value:'a\\b'}]){
    draft.filters=[{...rule,...changes}]
    assert.equal(modelQuery(models,draft).sql,'')
  }
  draft.selected=[]
  assert.match(modelQuery(models,draft).error,/返回字段/)
})
