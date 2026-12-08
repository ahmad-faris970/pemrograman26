void main() {
  // ===== 1. if, else if, else =====
  print('=== 1. if / else if / else ===');
  int umur = 17;
  if (umur >= 18) {
    print('Sudah dewasa');
  } else if (umur >= 13) {
    print('Remaja');
  } else {
    print('Anak-anak');
  }

  // ===== 2. switch-case =====
  print('\n=== 2. switch-case ===');
  int hari = 3;
  switch (hari) {
    case 1:
      print('Senin');
      break;
    case 2:
      print('Selasa');
      break;
    case 3:
      print('Rabu');
      break;
    default:
      print('Hari lainnya');
      break;
  }

  // ===== 3. for =====
  print('\n=== 3. for ===');
  for (int i = 1; i <= 3; i++) {
    print(i);
  }

  // ===== 4. while =====
  print('\n=== 4. while ===');
  int j = 1;
  while (j <= 3) {
    print(j);
    j++;
  }

  // ===== 5. do-while (jalan minimal sekali) =====
  print('\n=== 5. do-while ===');
  int k = 1;
  do {
    print(k);
    k++;
  } while (k <= 3);

  // ===== 6. for-in (untuk list) =====
  print('\n=== 6. for-in ===');
  List<String> buah = ['apel', 'pisang', 'jeruk'];
  for (var b in buah) {
    print(b);
  }
}