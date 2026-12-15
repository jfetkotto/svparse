
module m;
    localparam string s[integer] = '{0: "hello", 2: "world"};
    localparam string t = s[1];
    localparam logic[6:1] u = 4;

    localparam int i = foo();

    int bar;
    function automatic int foo;
        string k = s['x];
        logic l1 = 'x;
        byte b = t[l1];
        int q = 9;
        logic l2 = u[q];

        k[bar] = 1;
    endfunction
endmodule
