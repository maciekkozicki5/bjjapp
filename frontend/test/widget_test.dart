import 'package:flutter_test/flutter_test.dart';
import 'package:rolldex/main.dart';

void main() {
  testWidgets('app smoke test', (tester) async {
    await tester.pumpWidget(const RollDexApp());
    expect(find.byType(RollDexApp), findsOneWidget);
  });
}
