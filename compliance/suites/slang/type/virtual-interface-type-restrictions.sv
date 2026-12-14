
interface I;
endinterface

interface J;
  virtual I i;
endinterface

union { struct { virtual I i; } foo; } asdf;

module m(input struct { virtual I i; } foo);
  J j();
endmodule
