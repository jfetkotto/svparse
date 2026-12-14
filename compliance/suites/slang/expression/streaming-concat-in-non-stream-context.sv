
module m;
    logic [16777214:0] a;
    int i = {<<{a, a}} + 1;

    let known(sig) = (!($isunknown({>>{sig}})));

    property known_prop(sig, clk);
      @(clk) (!($isunknown({>>{sig}})));
    endproperty

    wire clk;
    assert property (known_prop(known(clk), clk));
endmodule
