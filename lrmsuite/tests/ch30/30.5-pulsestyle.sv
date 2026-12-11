// lrm: 30.7 30.7.1
// expect: pass
module m (input a, output y, z);
  specify
    pulsestyle_onevent y;
    pulsestyle_ondetect y, z;
    showcancelled y;
    noshowcancelled z;
    (a => y) = 1;
    specparam PATHPULSE$ = (2, 3);
    specparam PATHPULSE$a$y = (2, 3);
  endspecify
endmodule
