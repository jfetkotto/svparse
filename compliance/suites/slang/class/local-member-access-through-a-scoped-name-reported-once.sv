
class Base;
    static local int sl;
    local typedef int T;
endclass
module m;
    int x;
    initial x = Base::sl;
    Base::T t;
endmodule
