
module m;
    let l1(x = $bits(enum { A = 1 })) = x;
    let l2(int x) = $bits(enum { B = $bits(x) });

    int i = l1() + l2(1);
endmodule
