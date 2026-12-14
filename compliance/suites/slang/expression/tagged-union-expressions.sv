
module m;
    union tagged { int a; int b[]; void c; } foo;
    initial begin
        foo = tagged a 1;
        foo = tagged b '{1,2};
        foo = tagged c;
    end
endmodule
