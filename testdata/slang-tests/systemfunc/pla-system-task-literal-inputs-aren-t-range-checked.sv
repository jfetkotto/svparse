
module top;
    logic [1:7] mem[1:3];
    logic [1:3] o;
    initial $async$and$array(mem, 7'b1010101, o);
endmodule
