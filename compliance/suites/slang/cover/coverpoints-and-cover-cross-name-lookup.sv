
typedef int baz;
class C;
    baz foo;
    covergroup cg;
        bar: coverpoint foo;
        bax: coverpoint asdfasdf;
        cross foo, bar;
    endgroup
endclass

module m;
    C c = new;
endmodule
