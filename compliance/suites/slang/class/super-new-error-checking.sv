
class A;
    function new(int i); endfunction
endclass

class B extends A;
endclass

class C extends A(5); // ok
endclass

class D extends A(5);
    function new;
        super.new(5);
    endfunction
endclass

class E extends C(5);
endclass

class F extends A;
    function new;
        int i = 4;
        super.new(i);
        i++;
    endfunction
endclass

class G extends C();
    function new(int i = 4);
    endfunction
endclass

class H extends G;
endclass

module m;
endmodule
