import 'package:flutter/material.dart';
import '../../core/theme/app_theme.dart';

enum RdButtonKind { primary, ghost, danger }

class RdButton extends StatelessWidget {
  const RdButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.kind = RdButtonKind.primary,
    this.icon,
    this.fullWidth = false,
    this.disabled = false,
  });

  final String label;
  final VoidCallback? onPressed;
  final RdButtonKind kind;
  final Widget? icon;
  final bool fullWidth;
  final bool disabled;

  @override
  Widget build(BuildContext context) {
    final (bg, fg, border) = switch (kind) {
      RdButtonKind.primary => (RdColors.accent, Colors.white, Colors.transparent),
      RdButtonKind.ghost   => (RdColors.surface, RdColors.onBg, RdColors.border),
      RdButtonKind.danger  => (const Color(0xFFFEF2F2), RdColors.red, const Color(0xFFFCA5A5)),
    };

    return SizedBox(
      width: fullWidth ? double.infinity : null,
      child: TextButton(
        onPressed: disabled ? null : onPressed,
        style: TextButton.styleFrom(
          backgroundColor: bg,
          foregroundColor: fg,
          disabledBackgroundColor: bg.withAlpha(100),
          disabledForegroundColor: fg.withAlpha(100),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 13),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
            side: BorderSide(color: border),
          ),
          textStyle: const TextStyle(
            fontFamily: 'Inter',
            fontSize: 13,
            fontWeight: FontWeight.w600,
            letterSpacing: 0.04 * 13,
          ),
        ),
        child: Row(
          mainAxisSize: fullWidth ? MainAxisSize.max : MainAxisSize.min,
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            if (icon != null) ...[icon!, const SizedBox(width: 8)],
            Text(label.toUpperCase()),
          ],
        ),
      ),
    );
  }
}
