import 'package:flutter/material.dart';
import '../../core/theme/app_theme.dart';

enum MasteryLevel { concept, drilled, matLegal }

extension MasteryLevelX on MasteryLevel {
  String get label => switch (this) {
    MasteryLevel.concept  => 'Concept',
    MasteryLevel.drilled  => 'Drilled',
    MasteryLevel.matLegal => 'Mat Legal',
  };
  String get sub => switch (this) {
    MasteryLevel.concept  => 'Theoretical',
    MasteryLevel.drilled  => 'Static drill',
    MasteryLevel.matLegal => 'Live sparring',
  };
  Color get color => switch (this) {
    MasteryLevel.concept  => RdColors.muted,
    MasteryLevel.drilled  => RdColors.green,
    MasteryLevel.matLegal => RdColors.accent,
  };
}

class MasterySlider extends StatelessWidget {
  const MasterySlider({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final MasteryLevel value;
  final ValueChanged<MasteryLevel> onChanged;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: const Color(0xFFF1F5F9),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: RdColors.border),
      ),
      child: Row(
        children: MasteryLevel.values.map((level) {
          final active = value == level;
          return Expanded(child: _MasterySegment(level: level, active: active, onTap: () => onChanged(level)));
        }).toList(),
      ),
    );
  }
}

class _MasterySegment extends StatelessWidget {
  const _MasterySegment({
    required this.level,
    required this.active,
    required this.onTap,
  });

  final MasteryLevel level;
  final bool active;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = active ? level.color : RdColors.muted.withAlpha(100);

    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 160),
        padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 6),
        decoration: BoxDecoration(
          color: active
              ? level.color.withAlpha(30)
              : Colors.transparent,
          borderRadius: BorderRadius.circular(10),
          border: active
              ? Border.all(color: level.color.withAlpha(100))
              : null,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              level.label.toUpperCase(),
              style: TextStyle(
                fontFamily: 'Inter',
                fontSize: 11,
                fontWeight: FontWeight.w600,
                letterSpacing: 0.04,
                color: color,
              ),
            ),
            const SizedBox(height: 2),
            Text(
              level.sub,
              style: TextStyle(
                fontFamily: 'JetBrains Mono',
                fontSize: 9,
                color: color.withAlpha(178),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
