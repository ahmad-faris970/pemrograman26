// ===== Future =====
Future<String> fetchData() async {
  await Future.delayed(Duration(seconds: 1)); // pura-pura ambil data
  return 'Data berhasil diambil!';
}

// Cara 1: pakai async/await (lebih mudah dibaca)
Future<void> getDataAwait() async {
  print('Memulai pengambilan data...');
  String data = await fetchData();
  print(data);
}

// Cara 2: pakai then (cara klasik)
Future<void> getDataThen() {
  print('Memulai pengambilan data...');
  return fetchData().then((data) {
    print(data);
  }).catchError((e) {
    print('Terjadi error: $e');
  });
}

// ===== Stream =====
Stream<int> countNumbers(int max) async* {
  for (int i = 1; i <= max; i++) {
    await Future.delayed(Duration(milliseconds: 500));
    yield i; // kirim nilai ke stream
  }
}

void main() async {
  print('=== Future (await) ===');
  await getDataAwait();

  print('\n=== Future (then) ===');
  await getDataThen();

  print('\n=== Stream (listen) ===');
  await countNumbers(3)
      .listen((number) => print('Angka: $number'))
      .asFuture(); // tunggu sampai stream selesai

  print('\n=== Stream (await for) ===');
  await for (int number in countNumbers(3)) {
    print('Angka: $number');
  }

  print('\nSelesai!');
}