
int foo = a.baz.bar;

module a;
    if (1) begin : baz
        int bar = 0;
    end
endmodule
