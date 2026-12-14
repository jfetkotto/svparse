
primitive p(output o, input i);
	table
      1 : 1;
    endtable
endprimitive

module m;
    nettype real ntr;
    nettype shortreal nts;

    ntr r1, r2;
    rtranif1(r1, r2, 1);

    ntr r3;
    and(r3, 1);

    ntr r4;
    p p1(r4, 1);

    // This one is allowed.
    ntr r5, r6;
    tranif1(r5, r6, 1);

    ntr r7;
    wire r8;
    tran(r7, r8);

    ntr r9;
    nts r10;
    tranif0(r9, r10, 0);
endmodule
