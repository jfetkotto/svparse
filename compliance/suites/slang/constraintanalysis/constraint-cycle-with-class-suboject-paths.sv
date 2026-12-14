
class A;
    rand int value;
endclass

class B;
    A a;

    function new();
        a = new();
    endfunction
endclass

class C1;
    B b;
    function new();
        b = new();
    endfunction
endclass

class C2;
    B b;
    function new();
        b = new();
    endfunction
endclass

class D;
    rand int y;
    rand C1 c1;
    rand C2 c2;

    constraint noncircular {
        solve c1.b.a.value before y;
        solve y before c2.b.a.value;
    }

    constraint circular {
        solve c1.b.a.value before y;
        solve y before c1.b.a.value;
    }

endclass
