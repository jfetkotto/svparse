// lrm: 23.5
// expect: pass
extern module m (input a, output b);
extern module n #(parameter P = 1) (a, b);
module m (input a, output b); endmodule
module n #(parameter P = 1) (a, b); input a; output b; endmodule
module top; logic x, y; m u (x, y); endmodule
