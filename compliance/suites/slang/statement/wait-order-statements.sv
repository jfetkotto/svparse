
module m;
    event a, b, c;
    initial begin
        wait_order(a, b, c);
        wait_order(a, b, c) else $display("foo!");
        wait_order(a, b, c) $display("bar!");
        wait_order(a, b, c) $display("bar!"); else $display("foo!");
    end
endmodule
