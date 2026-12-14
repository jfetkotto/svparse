
class K;
    typedef int it;
    static int sv;
    static function int sf(); return 1; endfunction
endclass

class P #(type X = int); endclass

class Q #(type T = K);
    T::it bad1;
    int a = T::sv;
    int b = T::sf();
    P #(T::it) p;
    typedef T::it it2;
    var type(T::it) v;
    localparam type LT = T::it;
endclass

interface I;
    class CC; typedef int t; endclass
    typedef CC ct;
endinterface

module m(I i);
    typedef i.ct ict;
    typedef ict ict2;
    ict::t bad2;
    ict2::t bad3;
    typedef ict::t t2;
endmodule

module top;
    I i();
    m mm(i);
    Q q;
endmodule
