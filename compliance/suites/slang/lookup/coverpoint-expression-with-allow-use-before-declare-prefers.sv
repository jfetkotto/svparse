
module top;
  covergroup cg with function sample(bit [2:0] clear, bit [1:0] state);
    clear_cp: coverpoint clear;
    clear_x_state: cross clear, state;
  endgroup
  cg c = new;
endmodule
