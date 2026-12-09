import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart' show rootBundle;
import 'package:http/http.dart' as http;

class ApiClient {
  final String baseUrl;
  final http.Client _client;

  ApiClient({String? baseUrl, http.Client? client})
      : baseUrl = baseUrl ?? _defaultBaseUrl(),
        _client = client ?? http.Client();

  /// 数据来源两种，都是同一批数据（都来自档案目录）：
  /// 1. 配了 `--dart-define=PROVIDER_URL=https://...` → 直连 provider 接口；
  /// 2. 没配 → 空串，走构建时打进来的快照（`assets/data/` 下的 JSON）。
  ///
  /// 没配就不再兜底 localhost：静态站上那是必然失败的地址，不如直接读快照。
  /// 注意：不能在 Web 上使用 dart:io 的 Platform.environment
  /// （浏览器环境不支持，会导致页面初始化崩溃）。
  static String _defaultBaseUrl() {
    const injected = String.fromEnvironment('PROVIDER_URL');
    if (injected.isNotEmpty) return injected;
    if (!kIsWeb) {
      const env = String.fromEnvironment('PROVIDER_URL');
      if (env.isNotEmpty) return env;
    }
    return '';
  }

  /// 离线快照：把 assets 里的 JSON 读成列表；读不到就报错，不静默给空。
  Future<List<Map<String, dynamic>>> _snapshotList(String asset) async {
    try {
      final raw = await rootBundle.loadString(asset);
      return (jsonDecode(raw) as List<dynamic>)
          .map((e) => Map<String, dynamic>.from(e as Map))
          .toList();
    } catch (e) {
      throw Exception('读不到快照 $asset：构建时没有导出配方数据');
    }
  }

  Future<Map<String, dynamic>> _snapshotObject(String asset) async {
    try {
      final raw = await rootBundle.loadString(asset);
      return Map<String, dynamic>.from(jsonDecode(raw) as Map);
    } catch (e) {
      throw Exception('读不到快照 $asset');
    }
  }

  Future<List<String>> listProviders() async {
    final resp = await _client.get(Uri.parse('$baseUrl/providers'));
    _check(resp);
    return List<String>.from(jsonDecode(resp.body));
  }

  Future<Map<String, String>> sendFile({
    required String provider,
    required String localPath,
    required String remotePath,
  }) async {
    final resp = await _client.post(
      Uri.parse('$baseUrl/transfer/send'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'provider': provider,
        'local_path': localPath,
        'remote_path': remotePath,
      }),
    );
    _check(resp);
    return Map<String, String>.from(jsonDecode(resp.body));
  }

  Future<void> receiveFile({
    required String provider,
    required String url,
    required String localPath,
  }) async {
    final resp = await _client.post(
      Uri.parse('$baseUrl/transfer/receive'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'provider': provider,
        'url': url,
        'local_path': localPath,
      }),
    );
    _check(resp);
  }

  /// 配方清单：契约字段、验收标准、蓝图步骤，来自档案目录
  Future<List<Map<String, dynamic>>> listRecipes() async {
    if (baseUrl.isEmpty) return _snapshotList('assets/data/recipes.json');
    final resp = await _client.get(Uri.parse('$baseUrl/recipes'));
    _check(resp);
    return (jsonDecode(resp.body) as List<dynamic>)
        .map((e) => Map<String, dynamic>.from(e as Map))
        .toList();
  }

  /// 交付包列表：配方、时间、条数、判定进度与能否交付
  Future<List<Map<String, dynamic>>> listRecipeBundles() async {
    if (baseUrl.isEmpty) return _snapshotList('assets/data/recipe-bundles.json');
    final resp = await _client.get(Uri.parse('$baseUrl/recipe-bundles'));
    _check(resp);
    return (jsonDecode(resp.body) as List<dynamic>)
        .map((e) => Map<String, dynamic>.from(e as Map))
        .toList();
  }

  /// 单个交付包：契约原文、本次数据、判定与证据
  Future<Map<String, dynamic>> getRecipeBundle(String name) async {
    if (baseUrl.isEmpty) return _snapshotObject('assets/data/bundles/$name.json');
    final resp = await _client.get(
      Uri.parse('$baseUrl/recipe-bundles/${Uri.encodeComponent(name)}'),
    );
    _check(resp);
    return Map<String, dynamic>.from(jsonDecode(resp.body));
  }

  Future<Map<String, dynamic>> getVersion() async {
    final resp = await _client.get(Uri.parse('$baseUrl/version'));
    _check(resp);
    return Map<String, dynamic>.from(jsonDecode(resp.body));
  }

  void _check(http.Response resp) {
    if (resp.statusCode >= 400) {
      throw Exception('${resp.statusCode}: ${resp.body}');
    }
  }

  void dispose() => _client.close();
}
