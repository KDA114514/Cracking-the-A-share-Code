import type { SectorProfile, LeaderPair } from '../types'

export const SECTOR_KB: Readonly<Record<string, SectorProfile>> = {
  "半导体": {
    "position": "半导体全产业链",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "周期+国产替代，题材弹性大"
  },
  "半导体设备": {
    "position": "半导体上游设备",
    "profit": "中高",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "国产替代核心，高弹性高估值"
  },
  "集成电路制造": {
    "position": "晶圆制造代工",
    "profit": "中",
    "imagination": "中高",
    "stability": "高",
    "rigid": true,
    "feature": "重资产长协，跟随产能周期"
  },
  "集成电路封测": {
    "position": "封装测试(后端)",
    "profit": "低",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "刚需长协，利润薄、弹性低、逻辑明牌"
  },
  "数字芯片设计": {
    "position": "芯片设计",
    "profit": "中高",
    "imagination": "高",
    "stability": "中低",
    "rigid": false,
    "feature": "强研发、高毛利、高波动"
  },
  "模拟芯片设计": {
    "position": "模拟芯片设计",
    "profit": "高",
    "imagination": "中高",
    "stability": "中",
    "rigid": false,
    "feature": "产品型公司，稳态高毛利"
  },
  "软件开发": {
    "position": "软件/应用开发",
    "profit": "中",
    "imagination": "高",
    "stability": "中低",
    "rigid": false,
    "feature": "项目制，题材驱动、脉冲式行情"
  },
  "IT服务Ⅱ": {
    "position": "IT服务与系统集成",
    "profit": "低",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "项目型，弹性弱、跟随AI概念"
  },
  "通信设备": {
    "position": "通信设备制造",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "运营商资本开支驱动"
  },
  "光通信": {
    "position": "光模块/光器件",
    "profit": "中高",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "AI算力直接映射，高弹性"
  },
  "消费电子": {
    "position": "消费电子整机/零部件",
    "profit": "低",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "苹果链/安卓链，订单驱动"
  },
  "电池": {
    "position": "动力电池/储能",
    "profit": "中",
    "imagination": "中高",
    "stability": "中",
    "rigid": false,
    "feature": "产能出清，周期见底博弈"
  },
  "光伏设备": {
    "position": "光伏制造/设备",
    "profit": "低",
    "imagination": "中",
    "stability": "中低",
    "rigid": false,
    "feature": "产能过剩，左侧出清"
  },
  "白酒Ⅱ": {
    "position": "白酒(品牌消费)",
    "profit": "高",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "高ROE刚需，机构抱团、明牌"
  },
  "食品加工": {
    "position": "食品加工",
    "profit": "低",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "低弹性防御"
  },
  "贵金属": {
    "position": "黄金/贵金属",
    "profit": "中",
    "imagination": "中",
    "stability": "中高",
    "rigid": false,
    "feature": "金价驱动，避险属性"
  },
  "工业金属": {
    "position": "铜铝等工业金属",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": true,
    "feature": "顺周期，价格弹性"
  },
  "小金属": {
    "position": "稀土/钨钼等小金属",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "供给刚性+战略资源，题材弹性大"
  },
  "证券Ⅱ": {
    "position": "证券(券商)",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "高Beta，牛市旗手"
  },
  "保险Ⅱ": {
    "position": "保险",
    "profit": "中",
    "imagination": "中",
    "stability": "高",
    "rigid": false,
    "feature": "利率+权益双敏感"
  },
  "国有大型银行Ⅱ": {
    "position": "国有大行",
    "profit": "低",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "高股息防御，低波动"
  },
  "股份制银行Ⅱ": {
    "position": "股份行",
    "profit": "低",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "高股息，弹性略强于大行"
  },
  "城商行Ⅱ": {
    "position": "城商行",
    "profit": "低",
    "imagination": "低",
    "stability": "中高",
    "rigid": true,
    "feature": "区域经济绑定"
  },
  "房地产开发": {
    "position": "地产开发",
    "profit": "低",
    "imagination": "中",
    "stability": "中低",
    "rigid": false,
    "feature": "政策驱动，困境反转博弈"
  },
  "医疗器械": {
    "position": "医疗器械",
    "profit": "中高",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "集采扰动+出海逻辑"
  },
  "化学制药": {
    "position": "化学制药",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "集采+创新药分化"
  },
  "生物制品": {
    "position": "生物制品/疫苗",
    "profit": "中高",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "管线驱动"
  },
  "医疗服务": {
    "position": "医疗服务",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "连锁扩张，消费医疗"
  },
  "中药Ⅱ": {
    "position": "中药",
    "profit": "中",
    "imagination": "低",
    "stability": "高",
    "rigid": false,
    "feature": "政策友好，稳健"
  },
  "航空装备Ⅱ": {
    "position": "军工航空",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "军费+订单，题材属性强"
  },
  "航天装备Ⅱ": {
    "position": "军工航天",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "事件驱动强"
  },
  "军工电子Ⅱ": {
    "position": "军工电子",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "高弹性，订单驱动"
  },
  "电池/其他电源设备Ⅱ": {
    "position": "电源设备",
    "profit": "低",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "电网投资+储能"
  },
  "电网设备": {
    "position": "电网设备",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "特高压/配网投资"
  },
  "乘用车": {
    "position": "乘用车整车",
    "profit": "低",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "价格战+智能驾驶"
  },
  "汽车零部件": {
    "position": "汽车零部件",
    "profit": "低",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "绑定整车+出海"
  },
  "通用设备": {
    "position": "通用机械",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": true,
    "feature": "顺周期，弹性弱"
  },
  "专用设备": {
    "position": "专用设备",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "下游资本开支驱动"
  },
  "自动化设备": {
    "position": "工业自动化",
    "profit": "中",
    "imagination": "高",
    "stability": "中",
    "rigid": false,
    "feature": "机器人+AI映射"
  },
  "工程机械": {
    "position": "工程机械",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": false,
    "feature": "基建地产周期"
  },
  "煤炭开采": {
    "position": "煤炭开采",
    "profit": "高",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "高股息防御"
  },
  "电力": {
    "position": "电力",
    "profit": "低",
    "imagination": "低",
    "stability": "高",
    "rigid": true,
    "feature": "公用事业，低波动"
  },
  "航运港口": {
    "position": "航运/港口",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": true,
    "feature": "运价驱动"
  },
  "航空机场": {
    "position": "航空/机场",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": false,
    "feature": "出行复苏"
  },
  "游戏Ⅱ": {
    "position": "游戏",
    "profit": "中高",
    "imagination": "高",
    "stability": "中低",
    "rigid": false,
    "feature": "版号+AI，题材脉冲"
  },
  "广告营销": {
    "position": "广告营销",
    "profit": "低",
    "imagination": "中",
    "stability": "中低",
    "rigid": false,
    "feature": "经济后周期"
  },
  "传媒/数字媒体": {
    "position": "传媒",
    "profit": "低",
    "imagination": "高",
    "stability": "中低",
    "rigid": false,
    "feature": "AI应用+情绪驱动"
  },
  "旅游及景区": {
    "position": "旅游/景区",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": false,
    "feature": "节假日驱动"
  },
  "教育": {
    "position": "教育",
    "profit": "中",
    "imagination": "中",
    "stability": "中低",
    "rigid": false,
    "feature": "政策敏感"
  },
  "物流": {
    "position": "物流",
    "profit": "低",
    "imagination": "低",
    "stability": "中",
    "rigid": true,
    "feature": "成本驱动，弹性弱"
  },
  "塑料": {
    "position": "化工新材料/合成树脂",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "产品周期+政策路线切换"
  },
  "化学制品": {
    "position": "化学制品",
    "profit": "中",
    "imagination": "中",
    "stability": "中",
    "rigid": false,
    "feature": "原料价格+产能周期"
  }
}

export const LEADER_MAP: readonly LeaderPair[] = [
  [
    "银行",
    "银行板块看招商银行 / 工商银行为锚，股份行弹性看宁波银行 / 平安银行"
  ],
  [
    "白酒",
    "白酒看贵州茅台 / 五粮液，次高端看山西汾酒 / 泸州老窖"
  ],
  [
    "证券",
    "券商看中信证券 / 东方财富，弹性看同花顺 / 指南针"
  ],
  [
    "保险",
    "看中国平安 / 中国人寿"
  ],
  [
    "半导体",
    "看中芯国际 / 北方华创，封测看长电科技 / 通富微电"
  ],
  [
    "光伏",
    "看隆基绿能 / 阳光电源，逆变器看德业股份"
  ],
  [
    "电池",
    "看宁德时代 / 亿纬锂能"
  ],
  [
    "医药",
    "创新药看恒瑞医药 / 百济神州，CXO 看药明康德"
  ],
  [
    "汽车",
    "看比亚迪 / 长城汽车，零部件看拓普集团"
  ],
  [
    "通信",
    "看中兴通讯 / 中际旭创（光模块）"
  ],
  [
    "软件",
    "看金山办公 / 科大讯飞"
  ],
  [
    "计算机",
    "看科大讯飞 / 中科曙光"
  ],
  [
    "电力",
    "看长江电力 / 华能国际，绿电看三峡能源"
  ],
  [
    "军工",
    "看中航沈飞 / 中航光电"
  ],
  [
    "食品",
    "看伊利股份 / 海天味业"
  ],
  [
    "家电",
    "看美的集团 / 格力电器"
  ],
  [
    "地产",
    "看保利发展 / 招商蛇口"
  ],
  [
    "有色",
    "看紫金矿业 / 洛阳钼业"
  ],
  [
    "煤炭",
    "看中国神华 / 陕西煤业"
  ],
  [
    "钢铁",
    "看宝钢股份"
  ],
  [
    "化工",
    "看万华化学"
  ],
  [
    "机械",
    "看三一重工 / 恒立液压"
  ],
  [
    "电子",
    "看立讯精密 / 韦尔股份"
  ],
  [
    "传媒",
    "看分众传媒 / 芒果超媒"
  ],
  [
    "农业",
    "看牧原股份 / 海大集团"
  ],
  [
    "航空",
    "看中国国航 / 春秋航空"
  ],
  [
    "航运",
    "看中远海控"
  ],
  [
    "石油",
    "看中国石油 / 中国海油"
  ],
  [
    "建筑",
    "看中国建筑 / 中国交建"
  ],
  [
    "建材",
    "看海螺水泥 / 东方雨虹"
  ],
  [
    "环保",
    "看瀚蓝环境 / 伟明环保"
  ],
  [
    "纺织",
    "看华利集团 / 申洲国际"
  ],
  [
    "零售",
    "看永辉超市 / 王府井"
  ]
]
