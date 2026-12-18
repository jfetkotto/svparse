
module m;
    event e1, e2;
    logic a, y;
    always @(*) begin
        y = a;
        wait_order (e1, e2);
    end
endmodule
