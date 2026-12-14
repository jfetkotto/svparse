
module m;
    enum int { A = -1, B, C } e1;
    enum int { D = 2147483647, E } e2;  // max int, next should overflow
    enum byte { F = 126, G, H } e3;    // 126->127->overflow
endmodule
