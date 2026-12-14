
module m;
    int i;
    union tagged { int a; int b[]; void c; } foo;
    initial begin
        i = 1 + tagged a;
        foo = tagged baz 1;
        foo = tagged b;
        foo = tagged c 52;
        foo = tagged a 1 + 1;
    end
    union tagged packed { void N; bit [7:0] B; } pu = tagged B 1 + 1;
endmodule
