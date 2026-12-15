
module m;
    string s;
    localparam int a = s.len;
    localparam byte b = s.getc(0);
    localparam string c = s.toupper;
    localparam int d = s.compare("abc");
    localparam string e = s.substr(0, 2);
    localparam int f = s.atoi;
    localparam real g = s.atoreal;
endmodule
