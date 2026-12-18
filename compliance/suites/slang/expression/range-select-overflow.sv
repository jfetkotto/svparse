
module m;
    logic [4:0] asdf;
    int i = asdf[2147483647+:2];
    int j = asdf[-2147483647-:3];

    logic [2147483647:2147483646] foo;
    int k = foo[i+:5];

    localparam int l = func1();
    function automatic int func1;
        int a[3];
        int b = 2147483647;
        int c[2] = a[b+:2];
    endfunction

    localparam int n = func2();
    function automatic int func2;
        int a[];
        int b = 2147483647;
        int c[2] = a[b+:2];
    endfunction
endmodule
