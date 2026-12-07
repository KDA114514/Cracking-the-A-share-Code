import 'package:flutter/material.dart';

/// 全局配色与排版规范（浅色/深色双模式，与电脑端网页风格一致）
class AppColors {
  /// 是否深色模式（由 main.dart 在切换时设置）
  static bool isDark = false;

  static Color get primary => isDark ? const Color(0xFF6EA8FF) : const Color(0xFF1E5AA8);
  static Color get background => isDark ? const Color(0xFF12151C) : const Color(0xFFE8ECF4);
  static Color get card => isDark ? const Color(0xFF1E222B) : Colors.white;
  static Color get textPrimary => isDark ? const Color(0xFFE6E9F0) : const Color(0xFF2A2F3A);
  static Color get textSecondary => isDark ? const Color(0xFF9AA3B2) : const Color(0xFF8A93A3);
  static Color get divider => isDark ? const Color(0xFF2A303B) : const Color(0xFFEDF0F5);
  static Color get up => const Color(0xFFD43B3B); // 涨红（两模式通用）
  static Color get down => const Color(0xFF0A8F5B); // 跌绿
  static Color get warn => const Color(0xFFB06A00); // 警示橙
}

/// 正文段落样式（宽松行距，缓解密集感）
TextStyle get bodyStyle =>
    TextStyle(fontSize: 15, height: 1.8, color: AppColors.textPrimary);

/// 卡片标题样式
TextStyle get titleStyle => TextStyle(
      fontSize: 15.5,
      fontWeight: FontWeight.w600,
      color: AppColors.primary,
    );
