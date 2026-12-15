// lrm: 19.5.1.1 19.5
// expect: pass
// A with clause keeps the values of a bin for which its expression holds.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    coverpoint v { bins even[] = {[0:15]} with (item % 2 == 0); }
  endgroup
  cg c = new;
endmodule
