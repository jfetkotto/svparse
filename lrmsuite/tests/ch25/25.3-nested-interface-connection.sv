// lrm: 25.3
// expect: pass
interface inner;
  logic s;
  modport mp (input s);
endinterface
interface outer;
  inner i ();
  inner arr [2] ();
endinterface
module leaf (inner b);
endmodule
module leafmp (inner.mp b);
endmodule
module leafa (inner b [2]);
endmodule
module mid (outer p);
  leaf l (.b(p.i));
  leafmp m (.b(p.i.mp));
  leaf e (.b(p.arr[1]));
  leafa a (.b(p.arr));
endmodule
module m;
  outer x ();
  mid u (.p(x));
  leaf d (.b(x.i));
endmodule
