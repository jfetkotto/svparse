
module m;
    enum logic [2:0] { A, B } e;
    struct packed { logic [3:0] a; bit b; } s;
    union packed { logic [7:0] u; bit [7:0] v; } u;
endmodule
