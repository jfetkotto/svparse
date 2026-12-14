
module top;

struct packed {
    logic [1:0] mpp;
    logic [1:0] mode;
} status;

logic [3:0] a, b;

covergroup cg @(posedge status.mpp[0]);
    cross status.mpp, status.mode;
    cross a[1:0], b[1:0];
endgroup

cg cg_inst = new;

endmodule
