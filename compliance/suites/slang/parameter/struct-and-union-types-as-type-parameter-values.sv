
module m #(type TE = int) (); TE x; endmodule
class C #(type T = int); T v; endclass

module top;
    m #(struct {int a;}) u1();
    m #(.TE(union {int a; bit [31:0] b;})) u2();
    m #(struct packed {logic [3:0] a; logic b;}) u3();
    C #(struct {int a;}) c1;
    initial begin
        C #(struct {int a; real r;}) c2;
    end
endmodule
