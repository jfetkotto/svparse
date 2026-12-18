
module top;

localparam K = 4;
bit[31:0] inp = 128;
bit [K-1:0] out;

function automatic bit [K-1:0] f;
    input bit [31:0] K;

    $display("f: K=%d", K);
    f = 12;
endfunction

initial
begin
    out = f(inp);
    $display("inp=%d, out=%d", inp, out);
end

endmodule
