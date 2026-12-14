
module m;
    n #(4'd1) n1();
    n #(8'd1) n2();
endmodule

module n #(parameter p = 1);
    if ($bits(p) == 8) begin : blk
        $info("Hello");
    end
endmodule
