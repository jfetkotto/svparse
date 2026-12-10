//= unconnected_drive is recorded on each design element declared while it is in force (LRM 22.9)
module before_any (input logic a);
endmodule
`unconnected_drive pull1
module pulled_up (input logic a);
endmodule
interface pulled_if;
endinterface
`nounconnected_drive
module after_no (input logic a);
endmodule
//= pull0, ended by resetall (LRM 22.3)
`unconnected_drive pull0
module pulled_down (input logic a);
endmodule
`resetall
module after_reset (input logic a);
endmodule
