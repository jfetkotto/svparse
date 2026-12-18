
module m;
    struct { int a, b; } asdf;
    union tagged { int a; real b; } baz;
    initial begin
        if (asdf matches '{.c, .c}) begin end
        if (asdf matches tagged Foo) begin end
        if (baz matches tagged c) begin end
        if (baz matches tagged a tagged Foo) begin end
        if (baz matches '{.a, .b}) begin end
        if (asdf matches '{.a, .b, .c}) begin end
        if (asdf matches '{.a}) begin end
        if (asdf matches '{c: .*}) begin end
        if (asdf matches '{a: tagged Foo}) begin end
    end
endmodule
