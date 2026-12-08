void main() {
  // Aritmatika
  int a = 5;
  int b = 2;
  print('${a + b}, ${a - b}, ${a * b}, ${a / b}, ${a ~/ b}, ${a % b}');

  // Perbandingan
  print('${a == b}, ${a != b}, ${a > b}, ${a < b}');

  // Logika
  print('${true && false}, ${true || false}, ${!true}');

  // Penugasan
  int n = 10;
  n += 2;
  n *= 3;
  print(n); // 36

  // Increment & decrement
  n++;
  n--;
  print(n); // 36

  // Bitwise
  print('${6 & 3}, ${6 | 3}, ${6 ^ 3}, ${6 << 2}, ${6 >> 1}');

  // Ternary
  int nilai = 80;
  print((nilai > 75) ? 'Lulus' : 'Tidak Lulus');

  // Null-aware
  int? angka;
  print(angka ?? 10); // 10
  angka ??= 5;
  print(angka); // 5
}