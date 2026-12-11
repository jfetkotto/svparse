// lrm: 19.7 19.7.1 19.10
// expect: pass
module m (input logic [3:0] a, input logic clk);
  covergroup cg @(posedge clk);
    option.name = "n";
    option.comment = "c";
    option.weight = 2;
    option.goal = 90;
    option.at_least = 3;
    option.auto_bin_max = 16;
    option.cross_num_print_missing = 4;
    option.detect_overlap = 1;
    option.per_instance = 1;
    option.get_inst_coverage = 1;
    type_option.weight = 1;
    type_option.goal = 100;
    type_option.strobe = 1;
    type_option.merge_instances = 1;
    type_option.comment = "tc";
    coverpoint a { option.weight = 1; type_option.weight = 1; }
  endgroup
endmodule
