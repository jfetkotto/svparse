// lrm: 35.5.6.1
// expect: pass
// A formal argument of an import may be an open array: an unsized packed
// dimension that is the sole packed dimension, and unsized unpacked ones.
import "DPI-C" function void f1(input logic [127:0]);
import "DPI-C" function void f2(logic [127:0] i []);
import "DPI-C" function void f3(bit []);
import "DPI-C" function void f4(logic [] arrayNx3 [3:1]);
import "DPI-C" function void f5(bit [] arrayNxN []);

module m;
  logic [3:0] a;
  bit [7:0] b [3:1];
  bit [5:0] c [4];
  initial begin
    f3(a);
    f4(b);
    f5(c);
  end
endmodule
