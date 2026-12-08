void main() {
 
  var names = ['cristina', 'Bob', 'Charlie'];
  print(names[0]); // Alice
  names.add('Diana');
  names.remove('Bob');
  print(names); // [Alice, Charlie, Diana]

  var angka = [1, 2, 3];
  print([...angka, 4, 5]); // [1, 2, 3, 4, 5]

  // Map
  Map<String, int> ages = {'cristina': 25, 'Bob': 30};
  print(ages['cristina']); // 25
  ages['Diana'] = 28;
  ages.remove('Bob');
  print(ages); // {Alice: 25, Diana: 28}
  print(ages.containsKey('Alice')); // true

  // Set
  var unik = {1, 2, 3, 3, 4};
  print(unik); // {1, 2, 3, 4}
  var setA = {1, 2, 3};
  var setB = {3, 4, 5};
  print(setA.union(setB)); // {1, 2, 3, 4, 5}
  print(setA.intersection(setB)); // {3}
}