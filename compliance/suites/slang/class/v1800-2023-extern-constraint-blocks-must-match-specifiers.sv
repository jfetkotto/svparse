
class A;
    extern constraint :initial a;
    extern constraint :final b;
endclass

constraint A::a {}
constraint :final A::b {}
