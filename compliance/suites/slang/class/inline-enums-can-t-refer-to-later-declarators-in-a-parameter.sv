
module m1 #(type U = enum { A = $bits(T) }, T = int);
endmodule

module m2;
    localparam type U = enum { B = $bits(T) }, T = int;
endmodule

class c #(type U = enum { C = $bits(T) }, T = int);
endclass

module m3 #(type T = enum { D }, U = enum { D });
endmodule

module top;
    m1 a();
    m2 b();
    c c1;
    m3 d();
endmodule
