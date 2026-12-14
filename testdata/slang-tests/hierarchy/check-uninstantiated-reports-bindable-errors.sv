
module child(input logic a);
endmodule

module top;
    if (0) begin
        child child(.missing(1'b1));
        missing missing();
        string s;
        initial s.foobar();
    end
endmodule
