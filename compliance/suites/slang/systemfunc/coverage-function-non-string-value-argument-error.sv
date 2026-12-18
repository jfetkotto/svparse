
module top;
    int bad;
    initial begin
        int result;
        result = $coverage_control(0, 0, 0, bad);
    end
endmodule
