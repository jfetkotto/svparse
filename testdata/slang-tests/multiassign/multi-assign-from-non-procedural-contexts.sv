
module n(input k);
endmodule

primitive p(output a, input b, input c);
    table
        0 0 : 0;
        1 1 : 1;
    endtable
endprimitive

module m;
    int i, j, k, l;
    function f1;
        i = 1;
        return i;
    endfunction

    function f2;
        j = 1;
        return j;
    endfunction

    function f3;
        k = 1;
        return k;
    endfunction

    always_comb begin
        i = 1;
        j = 2;
        k = 3;
        l = 4;
    end

    logic r;
    assign r = f1();
    wire s = f2();

    checker c(output int o);
    endchecker

    c c1(r);
    initial c c2(r);

    n n1(f3());

    p p1(l, 0, 1);
endmodule
