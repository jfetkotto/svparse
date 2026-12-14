
class Base;
    int x;
    function void f(); endfunction
endclass

class Derived extends Base;
    // Overriding a method is not a property shadow.
    function void f(); endfunction
    // A property that doesn't exist in the base is fine.
    int z;
endclass

class Base2;
    int x;
endclass

class Mid extends Base2;
endclass

class Derived3 extends Mid;
    int x;
endclass
