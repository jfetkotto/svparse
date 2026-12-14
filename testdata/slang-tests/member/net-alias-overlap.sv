
module overlap(inout wire [15:0] bus16, inout wire [11:0] low12, high12, inout wire [32:0] c, inout wire [16:0] b, inout wire [32:0] b2);
    alias bus16 = {{high12[4:0], high12[6:0]}, bus16[3:0]} = {bus16[15:12], high12};
    alias low12[0:0] = a;
    alias low12 = {low12} = {low12};
    alias a = a;
    alias b[2:0] = {c[2:0]};
    alias b1 = {c[1:1]};
    alias b2 = c;
    alias bus16 = {high12[11:8], low12};
    alias bus16 = {high12, low12[3:0]};
    alias bus16 = {high12, bus16[3:0]} = {bus16[15:12], low12};
    module overlapnested(inout wire [15:0] bus15);
        alias bus15 = bus16;
        alias bus15 = bus16;
    endmodule
    overlapnested ov(bus16);
endmodule

module m1(input wire [15:0] a, input wire [1:0] b);
    alias {a[0], a[1]} = b[1:0];
    alias {a[0], a[1]} = b;
    alias a[1] = b[0];
    alias a[0] = b[1];
endmodule

module m2(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
    alias {b, b} = {c, d};
   alias {b, e}  = {c, d};
endmodule

module m3(input wire [15:0] a, input wire [2:0] b, input wire [2:0] c, input wire [2:0] d, input wire [2:0] e);
   alias b = d;
   alias {b, e[0]}  = {c, d[0]};
   alias e[1] = d[1];
   alias {b, e[0]}  = {c, d[0]};
   alias e[1] = d[2];
endmodule

module m10(input wire [15:0] a, input wire [15:0] b, input wire [14:0] c, input wire [15:0] d, input wire [2:0] e);
  alias b[14:0] = d[14:0];
  alias b  = {c, d[14]};
endmodule

module m11(input wire [15:0] a, input wire [1:0] b);
  alias a[1] = b[0];
  alias a[0] = b[0];
endmodule
