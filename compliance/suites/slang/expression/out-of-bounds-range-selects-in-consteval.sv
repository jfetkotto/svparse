
module m;
    string s[integer] = '{0: "hello", 2: "world"};
    string t = s[2:1];

    real r = 1.0;
    logic [7:0] u = 0;
    logic [1:0] v1 = u[r:0];
    logic [1:0] v2 = u[0:r];
    logic [1:0] v3 = u[1:2];
    logic [1:0] v4 = u[1+:-1];
    logic [9:0] v5 = u[1+:10];
    logic [1:0] v6 = u['x+:2];
    logic [9:0] v7 = u[u+:10];

    int w[] = {1};
    int x1[2] = w[u:1];
    int x2[2] = w[u+:-1];

    localparam int y[5] = {1,2,3,4,5};

    localparam int i1 = f1();
    localparam int i2 = f2();
    localparam int i3 = f3();
    localparam int i4 = f4();
    localparam int i5 = f5();
    localparam int i6 = f6();

    function automatic int f1;
        int a = -1;
        int b[] = y[a+:3];
        w[0:1] = {1,1};
    endfunction

    function automatic int f2;
        int c[];
        c[u+:2] = {1,2};
    endfunction

    function automatic int f3;
        integer a = 'x;
        int c[];
        c[a+:2] = {1,2};
    endfunction

    function automatic int f4;
        integer a = 'x;
        int c[$];
        c[2+:a] = {1,2};
    endfunction

    function automatic int f5;
        integer a = 'x;
        int c[3];
        int d[2] = c[a+:2];
    endfunction

    function automatic int f6;
        int c[];
        int d[20] = c[-10+:20];
    endfunction
endmodule
