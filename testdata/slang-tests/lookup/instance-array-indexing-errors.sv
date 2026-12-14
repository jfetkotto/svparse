
interface I;
    logic foo;
endinterface

module m;
    I array [-4:-1] ();

    I notArray ();

    always_comb array[0].foo = 1;
    always_comb array[].foo = 1;
    always_comb notArray[0].foo = 1;

    I arrayInv [-4:a] ();
    always_comb arrayInv[-4:-1][0].foo = 1;
    always_comb array[-4:-1][0].foo = 1;
    always_comb array[-4:a].foo = 1;

    always_comb array[-1:-4].foo = 1;
    always_comb array[-1+:-4].foo = 1;
    always_comb array[-1+:4].foo = 1;

    always_comb array[-2147483647-:3].foo = 1;
endmodule
