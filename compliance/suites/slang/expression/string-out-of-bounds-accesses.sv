
module m;
    localparam string s = "asdf";
    int i = s[2:3];

    localparam byte j = foo();
    function byte foo;
        automatic string t = s;
        t[11] += 4;
        return t[12];
    endfunction
endmodule
