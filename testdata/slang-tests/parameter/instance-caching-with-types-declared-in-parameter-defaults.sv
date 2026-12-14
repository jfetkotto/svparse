
module m;
    n n1();
    n n2();
    n #(2) n3();
    o o1();
    o o2();
    o #(2) o3();
endmodule

module n #(parameter int N = 1, type T = enum logic [N:0] { A } [1:0]);
    T t;
endmodule

module o #(parameter int N = 1, type T = struct { enum { B = N } y; });
    T t;
endmodule
