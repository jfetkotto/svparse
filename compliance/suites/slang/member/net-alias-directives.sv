
module byte_swap (inout wire [31:0] A, inout wire [31:0] B);
    alias {A[7:0],A[15:8],A[23:16],A[31:24]} = B;
endmodule

module byte_rip (inout wire [31:0] W, inout wire [7:0] LSB, MSB);
    alias W[7:0] = LSB;
    alias W[31:24] = MSB;
endmodule

module overlap1(inout wire [15:0] bus16, inout wire [11:0] low12, high12);
    alias bus16[11:0] = low12;
    alias bus16[15:4] = high12;
endmodule

module overlap2(inout wire [15:0] bus16, inout wire [11:0] low12, high12);
    alias bus16 = {high12, low12[3:0]};
    alias high12[7:0] = low12[11:4];
endmodule

module overlap3(inout wire [15:0] bus16, inout wire [11:0] low12, high12);
    alias low12 = bus16[11:0];
    alias high12 = bus16[15:4];
endmodule

module overlap4(inout wire [15:0] bus16, inout wire [11:0] low12, high12);
    alias {high12, low12[3:0]} = bus16;
    alias low12[11:4] = high12[7:0];
endmodule

module lib1_dff(input logic Reset, Clk, Data, Q, Q_Bar);
endmodule

module my_dff(rst, clk, d, q, q_bar);
    input rst, clk, d;
    output q, q_bar;
    alias rst = Reset = reset = RST;
    alias clk = Clk = clock = CLK;
    alias d = Data = data = D;
    alias q = Q;
    alias Q_ = q_bar = Q_Bar = qbar;
    lib1_dff my_dff (.*);
endmodule

module m;
    wire [1:0] a, b, c;
    alias a = b[1:0];
    alias c = b[1:0];
endmodule

module m1(input wire [15:0] a, input wire [1:0] b);
    alias {a[0], a[1]} = b[1:0];
endmodule

module m2(input wire [15:0] a, input wire [1:0] b);
    alias {a[0], a[1]} = b;
endmodule

module m3(input wire [15:0] a, input wire [1:0] b);
    alias a[1] = b[0];
    alias a[0] = b[1];
endmodule

module m4(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
    alias {a[1], c[0]} = {d[0], b[1]};
endmodule

module m5(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
    alias {b, b} = {c, d};
endmodule

module m6(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
   alias {b, e}  = {c, d};
endmodule

module m7(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
   alias b = d;
   alias {b, e[0]}  = {c, d[0]};
   alias e[1] = d[1];
endmodule

module m8(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
   alias {b, e[0]}  = {c, d[0]};
   alias e[1] = d[2];
endmodule

module m9(input wire [15:0] a, input wire [15:0] b, input wire [14:0] c, input wire [15:0] d, input wire [2:0] e);
  alias b[13:0] = d[13:0];
  alias b  = {c, d[14]};
endmodule

module m10(input wire [15:0] a, input wire [1:0] b);
  alias a[1] = b[0];
  alias a[0] = a[1];
endmodule
