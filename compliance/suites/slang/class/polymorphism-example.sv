
class A;
    virtual function void foo(); endfunction
endclass

class B extends A;
    function void foo(); endfunction
endclass

class C extends A;
    function void foo(); endfunction
endclass

module m;
    initial begin
        automatic A a[10];
        automatic B b = new;
        automatic C c = new;
        a[0] = b;
        a[1] = c;
        a[0].foo();
        a[1].foo();
    end
endmodule
