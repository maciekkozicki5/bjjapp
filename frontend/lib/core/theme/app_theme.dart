import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

abstract final class RdColors {
  static const background = Color(0xFFF9F9FB);
  static const surface    = Color(0xFFFFFFFF);
  static const onBg       = Color(0xFF0F172A);
  static const accent     = Color(0xFF7C3AED);
  static const accentDark = Color(0xFF6D28D9);
  static const border     = Color(0xFFE2E8F0);
  static const muted      = Color(0xFF94A3B8);
  static const green      = Color(0xFF10B981);
  static const red        = Color(0xFFEF4444);
}

abstract final class RdTextStyles {
  static TextTheme get textTheme => GoogleFonts.interTextTheme().copyWith(
    displayLarge:  GoogleFonts.inter(fontWeight: FontWeight.w700),
    headlineMedium: GoogleFonts.inter(fontWeight: FontWeight.w600),
    titleMedium:   GoogleFonts.inter(fontWeight: FontWeight.w600),
    bodyMedium:    GoogleFonts.inter(fontWeight: FontWeight.w400),
    labelSmall:    GoogleFonts.jetBrainsMono(
      fontWeight: FontWeight.w500,
      letterSpacing: 0.02,
    ),
  );
}

abstract final class AppTheme {
  static ThemeData light() => ThemeData(
    useMaterial3: true,
    colorScheme: ColorScheme.light(
      surface: RdColors.background,
      primary: RdColors.accent,
      onPrimary: Colors.white,
      secondary: RdColors.accentDark,
      onSurface: RdColors.onBg,
      outline: RdColors.border,
    ),
    scaffoldBackgroundColor: RdColors.background,
    textTheme: RdTextStyles.textTheme,
    appBarTheme: AppBarTheme(
      backgroundColor: RdColors.background,
      elevation: 0,
      scrolledUnderElevation: 0,
      titleTextStyle: GoogleFonts.inter(
        color: RdColors.onBg,
        fontSize: 17,
        fontWeight: FontWeight.w600,
      ),
      iconTheme: const IconThemeData(color: RdColors.onBg),
    ),
    dividerTheme: const DividerThemeData(color: RdColors.border, space: 1),
  );
}
