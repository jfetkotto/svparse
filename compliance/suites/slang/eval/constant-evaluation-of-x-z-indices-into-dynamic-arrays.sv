
module m;
    function automatic int f1(integer k);
        int a[integer];
        a[1] = 1;
        a[2] = 2;
        a.delete(k);
        return a.num() * 10 + a.exists(k);
    endfunction

    function automatic int f2();
        int a[integer];
        a[1] = 5;
        a['x] = 3;
        return a[32'bx] + a.num();
    endfunction

    function automatic int f3(integer i);
        int q[$] = '{1, 2, 3};
        int r[$] = q[i:1];
        q[i] = 99;
        return q[i] + r.size() + q.size();
    endfunction

    localparam int P1 = f1('x);
    localparam int P2 = f1(5);
    localparam int P3 = f2();
    localparam int P4 = f3('x);
endmodule
