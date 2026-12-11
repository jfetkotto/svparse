// lrm: 23.5
// expect: pass
extern module m (input a, output b);
module m (.*); input a; output b; endmodule
