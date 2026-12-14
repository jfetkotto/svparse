
function automatic int f1(int count);
    string s = "abcd";
    string t = {count{s}};
    return t.len();
endfunction

module m;
    localparam int i = f1(1000);
    localparam int j = f1(1001);
endmodule
