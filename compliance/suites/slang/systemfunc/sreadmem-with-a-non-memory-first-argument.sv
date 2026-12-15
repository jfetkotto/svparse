
module top;
    logic [7:0] notmem;
    initial $sreadmemb(notmem, 0, 3, "01");
endmodule
