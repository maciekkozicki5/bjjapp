import 'package:flutter/material.dart';
import '../../core/theme/app_theme.dart';

enum RdChipTone { defaultTone, accent, green, red }

class RdChip extends StatelessWidget {
  const RdChip({
    super.key,
    required this.label,
    this.onTap,
    this.active = false,
    this.tone = RdChipTone.defaultTone,
    this.small = false,
    this.icon,
  });

  final String label;
  final VoidCallback? onTap;
  final bool active;
  final RdChipTone tone;
  final bool small;
  final Widget? icon;

  @override
  Widget build(BuildContext context) {
    final (bg, border, fg) = _colors(active, tone);

    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 120),
        padding: EdgeInsets.symmetric(
          horizontal: small ? 10 : 12,
          vertical: small ? 5 : 7,
        ),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(999),
          border: Border.all(color: border),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (icon != null) ...[
              IconTheme(data: IconThemeData(color: fg, size: small ? 10 : 12), child: icon!),
              const SizedBox(width: 5),
            ],
            Text(
              label,
              style: TextStyle(
                fontFamily: 'JetBrains Mono',
                fontSize: small ? 11 : 12,
                fontWeight: FontWeight.w500,
                color: fg,
                letterSpacing: 0.02,
              ),
            ),
          ],
        ),
      ),
    );
  }

  static (Color, Color, Color) _colors(bool active, RdChipTone tone) {
    if (active) {
      return (
        RdColors.accent.withAlpha(26),
        RdColors.accent.withAlpha(102),
        RdColors.accent,
      );
    }
    return switch (tone) {
      RdChipTone.accent  => (RdColors.accent.withAlpha(20), RdColors.accent.withAlpha(80), RdColors.accent),
      RdChipTone.green   => (RdColors.green.withAlpha(20),  RdColors.green.withAlpha(80),  RdColors.green),
      RdChipTone.red     => (RdColors.red.withAlpha(20),    RdColors.red.withAlpha(80),    RdColors.red),
      RdChipTone.defaultTone => (
        const Color(0xFFF1F5F9),
        RdColors.border,
        RdColors.muted,
      ),
    };
  }
}
