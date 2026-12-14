// lrm: 19.10
// expect: pass
// option and type_option are structures whose members are read and written
// with the dot operator.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    option.per_instance = 1;
    coverpoint v { option.at_least = 2; }
  endgroup
  cg c = new;
endmodule
