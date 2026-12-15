
module m;
    string s = "hi";
    string r;
    initial r = s.substr(.x(0), .y(1));
endmodule
