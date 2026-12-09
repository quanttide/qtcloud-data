// 总览页组件测试
//
// 覆盖：
//  - 系统汇总：各模块统计卡片（需求/蓝图/契约/管道/执行/传输）
//  - 最近执行记录展示
//  - 无服务端依赖：不展示任何"连接失败"类错误卡

import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtcloud_data_studio/api/client.dart';
import 'package:qtcloud_data_studio/screens/dashboard.dart';
import 'package:qtcloud_data_studio/theme.dart';

Widget _wrap(Widget child) =>
    MaterialApp(theme: defaultThemeData, home: Scaffold(body: child));

/// 蓝图与契约的条数现在来自 `/recipes`（档案目录），测试给一条配方。
ApiClient _client() => ApiClient(
  baseUrl: 'http://provider.test',
  client: MockClient((_) async {
    final body = jsonEncode([
      {
        'recipe': {'slug': 'cpi-monthly-index', 'name': 'CPI 月度指数采集'},
        'blueprint': {
          'name': 'cpi-monthly-fetch',
          'steps': [
            {'name': '查转载库'},
          ],
        },
        'bundles': 1,
      },
    ]);
    return http.Response.bytes(utf8.encode(body), 200, headers: {
      'content-type': 'application/json; charset=utf-8',
    });
  }),
);

void main() {
  testWidgets('总览页：汇总各模块统计与最近执行（seed 数据）', (tester) async {
    await tester.pumpWidget(_wrap(DashboardScreen(client: _client())));
    await tester.pumpAndSettle();

    // 标题与模块统计卡
    expect(find.text('总览'), findsWidgets);
    expect(find.textContaining('数据云系统汇总'), findsOneWidget);
    for (final label in ['需求', '蓝图', '契约', '管道', '执行', '传输']) {
      expect(find.text(label), findsWidgets);
    }
    // 数字断言只覆盖仍读 seed 的模块：需求 1、管道 2、执行 3、传输 6
    expect(find.text('1'), findsWidgets);
    expect(find.text('2'), findsWidgets);
    expect(find.text('3'), findsWidgets);
    expect(find.text('6'), findsOneWidget);

    // 最近执行记录（量潮科技数字化案例）
    expect(find.text('最近执行'), findsOneWidget);
    expect(find.textContaining('resolution-33w'), findsOneWidget);

    // 无服务端错误卡
    expect(find.textContaining('连接失败'), findsNothing);
    expect(tester.takeException(), isNull);
  });
}
