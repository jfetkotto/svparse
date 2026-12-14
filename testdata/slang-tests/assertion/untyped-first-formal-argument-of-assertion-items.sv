
checker c1(untyped a);
endchecker

module m;
    sequence s1(untyped a);
        a;
    endsequence

    property p1(untyped a);
        a;
    endproperty

    let l1(untyped a) = a;
endmodule
