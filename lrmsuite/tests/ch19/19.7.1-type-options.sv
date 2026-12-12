// lrm: 19.7.1 19.7
// expect: pass
// type_option members set options for the covergroup type as a whole.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    type_option.weight = 2;
    type_option.goal = 90;
    type_option.comment = "t";
    type_option.strobe = 0;
    type_option.merge_instances = 1;
    coverpoint v { type_option.weight = 1; }
  endgroup
  cg c = new;
endmodule
