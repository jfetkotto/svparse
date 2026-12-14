
module child;
    logic mySignal;
endmodule

module top;
    child c();
    initial begin
        c.mySignal_ = 1;
    end
endmodule
