require('../Portable/bundle/Web/catalog.js');
require('../Web/i18n.js');
I18n.set('zh');
const test = require('node:test');
const assert = require('node:assert/strict');
require('../Web/plan.js');
const { groups, instruction } = globalThis.Plan;

const label = id => ({ codex: 'Codex', dsh: 'DeepSeek Harness', claude: 'Claude Code' })[id];

function example() {
  return {
    title: '城市观察',
    prompt: '  设计一份城市声音采集方案。\n列出所需设备。  ',
    targets: ['codex', 'dsh'],
    stages: [
      { title: '调研', role: '研究员', goal: '收集样例。', skills: ['search', 'index'] },
      { title: '策划', role: '编辑', goal: '整理录音路线。', skills: ['outline', 'index'],
        client: 'codex', model: 'editor-v2', mcps: ['map', 'files'] },
      { title: '核对', role: '制片', goal: '核对交通和设备。', skills: ['review'], client: 'claude' },
      { title: '交付', role: '项目经理', goal: '汇总交付物。', skills: [], client: '' },
    ],
  };
}

test('unassigned stages go to every target, explicit assignments override the target list', () => {
  const draft = example();
  const before = example();
  const [first, second, third, last] = draft.stages;
  assert.deepEqual(groups(draft), [
    { client: 'codex', stages: [first, second, last], names: ['search', 'index', 'outline'] },
    { client: 'dsh', stages: [first, last], names: ['search', 'index'] },
    { client: 'claude', stages: [third], names: ['review'] },
  ]);
  assert.deepEqual(draft, before);
});

test('only explicit assignments survive when all default targets are removed', () => {
  const draft = example();
  draft.targets = [];
  assert.deepEqual(groups(draft).map(g => g.client), ['codex', 'claude']);
  draft.stages = [];
  assert.deepEqual(groups(draft), []);
});

test('a client can have a valid stage with no skills', () => {
  const draft = example();
  draft.stages = draft.stages.slice(-1);
  assert.deepEqual(groups(draft), draft.targets.map(client => ({ client, stages: draft.stages, names: [] })));
});

test('full instruction uses the trimmed prompt, role, goal and optional resources', () => {
  const draft = example();
  const output = instruction(draft, label);
  assert.ok(output.includes('\n' + draft.prompt.trim() + '\n'));
  for (const [index, stage] of draft.stages.entries()) {
    assert.ok(output.includes('第 ' + (index + 1) + ' 阶段 · ' + stage.title + '（' + stage.role + '）'));
    assert.ok(output.includes(stage.goal));
  }
  assert.match(output, /指派客户端：Codex/);
  assert.match(output, /指派客户端：Claude Code/);
  assert.match(output, /优先使用技能：outline、index/);
  assert.match(output, /MCP：map、files/);
  assert.match(output, /建议模型：editor-v2/);
  assert.match(output, /发布、付费或删除文件前先向我确认/);
  assert.doesNotMatch(output, /undefined|null/);
});

test('a copied client brief keeps original stage numbers and excludes other clients’ resources', () => {
  const draft = example();
  const subset = groups(draft).find(g => g.client === 'dsh').stages;
  const output = instruction(draft, label, subset);
  assert.deepEqual(output.match(/第 \d+ 阶段/g), ['第 1 阶段', '第 4 阶段']);
  assert.match(output, /search、index/);
  assert.doesNotMatch(output, /outline|review|录音路线|核对交通|editor-v2|MCP|指派客户端/);
});

test('a blank prompt falls back to the title and omits empty choices', () => {
  const draft = example();
  draft.prompt = '  \n ';
  draft.stages = draft.stages.slice(-1);
  const output = instruction(draft, label);
  assert.ok(output.includes(draft.title));
  assert.doesNotMatch(output, /技能：|模型：|MCP：|指派客户端/);
});
