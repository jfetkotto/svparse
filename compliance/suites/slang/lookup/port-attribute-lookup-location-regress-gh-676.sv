
interface I;
endinterface

module m (
    clk,
    ram,
    iface
);
parameter S = "no_rw_check";

input logic clk;

(* ramstyle = S *)
output reg [31:0] ram [15:0];

(* ramstyle = S *)
I iface;

endmodule
