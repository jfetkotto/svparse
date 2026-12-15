
package types;
  typedef struct packed {int value;} data_t;
endpackage

module dut #(parameter type T = types::data_t)();
endmodule

module monitor #(parameter type T = logic)();
endmodule

module top;
  dut u_dut();
  bind dut monitor #(.T(T)) u_monitor();
endmodule
