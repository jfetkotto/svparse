
module m #(type T = enum { A }, U = enum { B }, parameter enum { C } v = C, w = C);
    parameter enum { D } x = D, y = D;
    localparam enum { E } z = E, q = E;
    T t = A;
    U u = B;
endmodule

class c #(type T = enum { A }, U = enum { B }, parameter enum { C } v = C, w = C);
    localparam enum { E } z = E, q = E;
    T t = A;
    U u = B;
endclass

module top;
    m m1();
    c c1;
    c #(.U(int)) c2;
endmodule
