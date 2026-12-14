
class A;
    function new(int i); endfunction
endclass

class B extends A;
    function int g;
        super = new;
        return super.foo;
    endfunction

    function new;
        super.new(4);
    endfunction
endclass

class C;
    function void g;
        super.bar = 1;
        this.super.new();
    endfunction
endclass

module m;
    initial super.foo = 1;
endmodule
