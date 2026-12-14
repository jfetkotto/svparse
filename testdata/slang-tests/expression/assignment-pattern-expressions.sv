
module m;
    // Simple patterns, different target types
    struct packed { int a; logic [3:0] b; } a = '{9000, 13};
    struct { int a; real b; } b = '{1, 3.14};
    logic [3:1][2:5] c = '{3'd2, 3'd5, 3'd6};
    real d[2:5] = '{1.1, 1.2, 1.3, 1.4};
    int e[] = '{0:1, 1:2, 2:3};
    int f[*] = '{1:1, 2:2, 3:3};
    int g[$] = '{3 {1}};
    enum logic[1:0] { A, B } h = '{1, 0};
endmodule
