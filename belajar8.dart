// Class & constructor
class Person {
  String name;
  int age;

  Person(this.name, this.age);

  void greet() => print('Halo, nama saya $name, usia $age tahun.');
}

// Named constructor
class Car {
  String brand;
  String model;

  Car(this.brand, this.model);
  Car.electric(this.model) : brand = 'Tesla';
}

// Inheritance, super, polymorphism
class Animal {
  void makeSound() => print('Suara hewan...');
}

class Dog extends Animal {
  @override
  void makeSound() {
    super.makeSound();
    print('Guk guk!');
  }
}

// Mixin
mixin Flyable {
  void fly() => print('Terbang...');
}

class Bird with Flyable {}

// Enkapsulasi
class BankAccount {
  String _accountNumber;

  BankAccount(this._accountNumber);

  String get accountNumber => '****${_accountNumber.substring(4)}';
}

// Abstract class
abstract class Shape {
  void draw();
}

class Circle extends Shape {
  @override
  void draw() => print('Menggambar lingkaran...');
}

// Interface
class Flyer {
  void fly() => print('Terbang...');
}

class Airplane implements Flyer {
  @override
  void fly() => print('Pesawat terbang...');
}

void main() {
  Person('cristina', 20).greet();

  var tesla = Car.electric('Model 3');
  print('${tesla.brand} ${tesla.model}');

  Animal animal = Dog(); // polymorphism
  animal.makeSound();

  Bird().fly();
  print(BankAccount('1234567890').accountNumber);
  Circle().draw();
  Airplane().fly();
}