
class A;
    function int foo(int i); endfunction
    function A func; endfunction
endclass

module m;
    A bar = new;
    int i = bar.func().foo(3);
endmodule
