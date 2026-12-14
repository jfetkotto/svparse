
module top;
    reg [7:0] r;
    string s;

    initial begin
        $deposit(r);           // too few arguments
        $deposit(r, 8'h0, 0);  // too many arguments
        $deposit(r, s);        // incompatible type: string vs integral
    end
endmodule
