
virtual class C;
    pure virtual function int foo(int a, real b = 1.1);
endclass

module m;
    C c1;
    initial begin
        automatic int i = c1.foo(3);
    end
endmodule
