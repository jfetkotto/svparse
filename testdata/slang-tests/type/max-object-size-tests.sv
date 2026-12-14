
module m;
    logic [7:0] foo;
    logic [7:0] bar[];
    int baz[999999999];
    struct { logic a[2147483647]; logic [7:0] b[2147483647]; } biz;
    struct packed { logic [16777214:0] a; logic [16777214:0] b; } boz;

    initial begin
        $display(foo[2147483647:1]);
        $display(bar[-2147483647:2147483647]);
    end
endmodule

class C;
    logic a[2147483647];
    logic [7:0] b[2147483647];
endclass

class D;
    int foo[9999999];
endclass

module n;
    D d[1000];
    struct { int a; D d; } asdf [1000];
endmodule
