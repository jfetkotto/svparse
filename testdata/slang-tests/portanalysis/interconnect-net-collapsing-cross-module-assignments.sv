
module netlist;
  interconnect w;
  dut4 child4();
  dut2 child1(w);
  dut3 child3(w);
endmodule

module dut1(output wand w);
  assign w = 1;
endmodule

module dut2(output wor w);
  assign w = 0;
endmodule

module dut3(input wire w);
  initial #10 $display(w);
endmodule

module dut4;
  dut1 child2(netlist.w);
endmodule
