
class Base;
    int x;
    int y;
endclass

class Derived extends Base;
    int x;  // shadows Base::x
endclass
