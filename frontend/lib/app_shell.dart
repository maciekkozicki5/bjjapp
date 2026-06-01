import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'core/theme/app_theme.dart';

class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.shell});

  final StatefulNavigationShell shell;

  static const _tabs = [
    _TabItem(label: 'Skill Tree', icon: Icons.account_tree_outlined, activeIcon: Icons.account_tree),
    _TabItem(label: 'Training',   icon: Icons.edit_note_outlined,     activeIcon: Icons.edit_note),
    _TabItem(label: 'Gameplan',   icon: Icons.fork_right_outlined,    activeIcon: Icons.fork_right),
    _TabItem(label: 'Nemesis',    icon: Icons.person_outlined,        activeIcon: Icons.person),
  ];

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: shell,
      bottomNavigationBar: _RdBottomNav(
        currentIndex: shell.currentIndex,
        onTap: (i) => shell.goBranch(i, initialLocation: i == shell.currentIndex),
        tabs: _tabs,
      ),
    );
  }
}

class _TabItem {
  const _TabItem({required this.label, required this.icon, required this.activeIcon});
  final String label;
  final IconData icon;
  final IconData activeIcon;
}

class _RdBottomNav extends StatelessWidget {
  const _RdBottomNav({
    required this.currentIndex,
    required this.onTap,
    required this.tabs,
  });

  final int currentIndex;
  final ValueChanged<int> onTap;
  final List<_TabItem> tabs;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: const BoxDecoration(
        color: RdColors.surface,
        border: Border(top: BorderSide(color: RdColors.border)),
      ),
      child: SafeArea(
        top: false,
        child: SizedBox(
          height: 60,
          child: Row(
            children: List.generate(tabs.length, (i) {
              final active = i == currentIndex;
              final tab = tabs[i];
              return Expanded(
                child: GestureDetector(
                  onTap: () => onTap(i),
                  behavior: HitTestBehavior.opaque,
                  child: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      // active indicator line at top
                      AnimatedContainer(
                        duration: const Duration(milliseconds: 160),
                        height: 2,
                        width: active ? 28 : 0,
                        decoration: BoxDecoration(
                          color: RdColors.accent,
                          borderRadius: BorderRadius.circular(2),
                        ),
                      ),
                      const SizedBox(height: 8),
                      Icon(
                        active ? tab.activeIcon : tab.icon,
                        size: 22,
                        color: active ? RdColors.accent : RdColors.muted,
                      ),
                      const SizedBox(height: 3),
                      Text(
                        tab.label.toUpperCase(),
                        style: TextStyle(
                          fontFamily: 'Inter',
                          fontSize: 9,
                          fontWeight: FontWeight.w600,
                          letterSpacing: 0.08,
                          color: active ? RdColors.accent : RdColors.muted,
                        ),
                      ),
                    ],
                  ),
                ),
              );
            }),
          ),
        ),
      ),
    );
  }
}
