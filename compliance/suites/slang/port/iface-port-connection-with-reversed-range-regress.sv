
interface bus(input clk);
	logic a;
endinterface

module m1(bus intf [0:1]);
	wire w = intf[0].a;
endmodule

module top(input logic clk);
	bus top_bus[1:0](clk);
	m1 m1i(top_bus);
endmodule
