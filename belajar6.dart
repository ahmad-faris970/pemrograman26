// Fungsi dengan return value
int tambah(int a, int b) {
  return a + b;
}

// Parameter posisi
void sapa(String nama) {
  print('Halo, $nama!');
}

// Parameter opsional posisi: pakai []
void sapaOpsional(String nama, [String? sapaan]) {
  print('Halo, ${sapaan ?? 'teman'} $nama!');
}

// Parameter bernama: pakai {}
void tampilkanProfil({required String nama, int umur = 0}) {
  print('Nama: $nama, Umur: $umur');
}

// Fungsi tanpa nilai kembali (void)
void cetakHello() {
  print('Hello World');
}

// Fungsi sebagai parameter
int hitung(int x, int y, int Function(int, int) operasi) {
  return operasi(x, y);
}

// Lambda (arrow function)
int kali(int a, int b) => a * b;

// Fungsi rekursif
int faktorial(int n) {
  if (n <= 1) return 1;
  return n * faktorial(n - 1);
}

void main() {
  print('Program dimulai di sini.');

  print('tambah(2, 3)    : ${tambah(2, 3)}'); // 5

  sapa('Faris');
  sapaOpsional('Faris');
  sapaOpsional('Faris', 'Kak');
  tampilkanProfil(nama: 'Faris', umur: 20);
  tampilkanProfil(nama: 'Cristina'); // umur pakai default 0

  cetakHello();

  print('hitung(4, 5, *) : ${hitung(4, 5, (a, b) => a * b)}'); // 20

  // Fungsi anonim disimpan di variabel
  var salam = () {
    print('Halo Dunia!');
  };
  salam();

  print('kali(3, 4)      : ${kali(3, 4)}'); // 12
  print('faktorial(5)    : ${faktorial(5)}'); // 120
}