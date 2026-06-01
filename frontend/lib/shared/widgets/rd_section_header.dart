import 'package:flutter/material.dart';
import '../../core/theme/app_theme.dart';

class RdSectionHeader extends StatelessWidget {
  const RdSectionHeader({
    super.key,
    required this.title,
    this.subtitle,
    this.trailing,
  });

  final String title;
  final String? subtitle;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title.toUpperCase(),
                  style: const TextStyle(
                    fontFamily: 'Inter',
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    color: RdColors.muted,
                    letterSpacing: 0.14,
                  ),
                ),
                ...?(subtitle != null
                    ? [
                        const SizedBox(height: 4),
                        Text(
                          subtitle!,
                          style: const TextStyle(
                            fontFamily: 'JetBrains Mono',
                            fontSize: 11,
                            color: RdColors.muted,
                          ),
                        ),
                      ]
                    : null),
              ],
            ),
          ),
          ...?(trailing != null ? [trailing!] : null),
        ],
      ),
    );
  }
}
