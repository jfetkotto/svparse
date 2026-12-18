
module top;
    int a[];
    int b;
    hard h1({});
    hard h2('{default:0});
    hard h3(tagged A);
    hard h4({<<{a with [b]}});
    hard h5({a, b});
endmodule
