
class A;
    pure virtual function int foo();
endclass

virtual class C;
    pure virtual function int foo(int a, real b = 1.1);
endclass

function int C::foo(int a, real b = 1.1);
endfunction

virtual class D extends C;
endclass

class E extends D;
    function int foo(int a, real b = 1.1); endfunction
endclass

class F extends D;
endclass

module m;
endmodule
