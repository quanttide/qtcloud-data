// 配方数据页与交付包详情页的组件测试
//
// 覆盖：
//  - 列表：按 provider 返回的交付包渲染配方、条数、判定进度、能否交付
//  - 详情：契约验收标准、数据表（原始值与解析值并排）、判定逐条与证据
//  - 空数据：如实说明这一轮没采到数据，不补白
//  - 接口失败：给错误与重试入口

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_data_studio/api/client.dart';
import 'package:qtcloud_data_studio/screens/recipe_bundle_detail.dart';
import 'package:qtcloud_data_studio/screens/recipe_data.dart';
import 'package:qtcloud_data_studio/theme.dart';

Widget _wrap(Widget child) =>
    MaterialApp(theme: defaultThemeData, home: Scaffold(body: child));

ApiClient _client(Future<http.Response> Function(http.Request) handler) =>
    ApiClient(baseUrl: 'http://provider.test', client: MockClient(handler));

/// 响应必须按 UTF-8 造：默认 Response 走 latin-1，中文会解码失败。
http.Response _json(Object body, [int status = 200]) => http.Response.bytes(
      utf8.encode(jsonEncode(body)),
      status,
      headers: {'content-type': 'application/json; charset=utf-8'},
    );

const _bundleName = 'nbs-cpi-index-20261209T112142Z';

Map<String, dynamic> _detailJson({int count = 1}) => {
      'name': _bundleName,
      'recipe': {
        'recipe': {
          'slug': 'nbs-cpi-index',
          'name': '国家统计局 CPI 月度指数采集',
          'summary': '取居民消费价格指数月度序列',
          'acceptance': [
            {
              'id': 'reachable',
              'standard': '接口能返回数据',
              'check': '请求取数接口',
              'evidence': '状态与耗时',
            },
            {
              'id': 'series-window',
              'standard': '近 12 个月齐全',
              'check': '按月查缺口',
              'evidence': '缺哪些月',
            },
          ],
        },
      },
      'dataset': {
        'recipe': 'nbs-cpi-index',
        'collected_at': '2026-12-09T11:21:42Z',
        'keywords': ['A0101'],
        'count': count,
        'records': count == 0
            ? []
            : [
                {
                  'period': '2026-11',
                  'indicator': '居民消费价格指数',
                  'raw': '102.1',
                  'value': 102.1,
                  'unit': '上年同月=100',
                  'source': '国家统计局 国家数据平台',
                },
              ],
      },
      'manifest': {
        'progress': count == 0 ? '0/2' : '2/2',
        'generated_at': '2026-12-09T11:21:42Z',
        'judgments': [
          {
            'criterion': 'reachable',
            'passed': count > 0,
            'evidence':
                'https://data.stats.gov.cn/easyquery.htm → 403（61ms）；被挡：站点 WAF 按 UrlACL 拦',
          },
          {
            'criterion': 'series-window',
            'passed': count > 0,
            'evidence': '近 12 个月齐全'
          },
        ],
      },
    };

/// 详情页内容较长：给个高窗口，避免 ListView 只构建首屏导致断言找不到下方内容。
void _tallView(WidgetTester tester) {
  tester.view.physicalSize = const Size(1400, 4000);
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);
}

void main() {
  testWidgets('列表页：按 provider 返回渲染交付包', (tester) async {
    final client = _client((req) async {
      expect(req.url.path, '/recipe-bundles');
      return _json([
        {
          'name': _bundleName,
          'recipe': 'nbs-cpi-index',
          'generated_at': '2026-12-09T11:21:42Z',
          'progress': '4/5',
          'count': 12,
          'artifact_type': 'pre_review',
          'size': 2048,
        },
      ]);
    });

    await tester.pumpWidget(_wrap(RecipeDataScreen(client: client)));
    await tester.pumpAndSettle();

    expect(find.text('nbs-cpi-index'), findsOneWidget);
    expect(find.textContaining('12 条数据'), findsOneWidget);
    expect(find.textContaining('判定 4/5'), findsOneWidget);
    expect(find.text('待审'), findsOneWidget);
  });

  testWidgets('列表页：可交付时标可交付', (tester) async {
    final client = _client(
      (req) async => _json([
        {
          'name': 'b1',
          'recipe': 'market-management',
          'generated_at': '2026-12-09T11:21:42Z',
          'progress': '5/5',
          'count': 3,
          'artifact_type': 'final_delivery',
          'size': 1024,
        },
      ]),
    );

    await tester.pumpWidget(_wrap(RecipeDataScreen(client: client)));
    await tester.pumpAndSettle();

    expect(find.text('可交付'), findsOneWidget);
  });

  testWidgets('列表页：没有交付包时给出怎么产生', (tester) async {
    final client = _client((req) async => _json(const []));

    await tester.pumpWidget(_wrap(RecipeDataScreen(client: client)));
    await tester.pumpAndSettle();

    expect(find.textContaining('还没有交付包'), findsOneWidget);
  });

  testWidgets('列表页：接口失败给错误与重试', (tester) async {
    final client = _client(
      (req) async => http.Response('boom', 500),
    );

    await tester.pumpWidget(_wrap(RecipeDataScreen(client: client)));
    await tester.pumpAndSettle();

    expect(find.textContaining('读取交付包失败'), findsOneWidget);
    expect(find.widgetWithText(ElevatedButton, '重试'), findsOneWidget);
  });

  testWidgets('详情页：契约标准、数据表原文值与解析值、判定逐条', (tester) async {
    final client = _client((req) async {
      expect(req.url.path, '/recipe-bundles/$_bundleName');
      return _json(_detailJson());
    });

    _tallView(tester);
    await tester.pumpWidget(
      _wrap(RecipeBundleDetailScreen(name: _bundleName, client: client)),
    );
    await tester.pumpAndSettle();

    // 契约原文照登（标准表一处、判定一处）
    expect(find.text('reachable'), findsNWidgets(2));
    expect(find.text('接口能返回数据'), findsOneWidget);
    expect(find.text('按月查缺口'), findsOneWidget);

    // 数据表：原始值与解析值并排，来源与口径逐行给出
    expect(find.text('2026-11'), findsOneWidget);
    expect(find.text('102.1'), findsNWidgets(2)); // 原始值 + 解析值
    expect(find.text('上年同月=100'), findsOneWidget);
    expect(find.text('国家统计局 国家数据平台'), findsOneWidget);

    // 判定：通过 2/2
    expect(find.textContaining('通过 2/2'), findsOneWidget);
    expect(find.text('PASS'), findsNWidgets(2));
  });

  testWidgets('详情页：没采到数据时如实说明，并保留失败证据', (tester) async {
    final client = _client(
      (req) async => _json(_detailJson(count: 0)),
    );

    _tallView(tester);
    await tester.pumpWidget(
      _wrap(RecipeBundleDetailScreen(name: _bundleName, client: client)),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('这一轮没有采到数据'), findsOneWidget);
    expect(find.text('FAIL'), findsNWidgets(2));
    expect(find.textContaining('被挡：站点 WAF'), findsOneWidget);
  });
}
