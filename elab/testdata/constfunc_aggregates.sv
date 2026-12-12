package p;
  typedef struct { int a; int b; } st_E;
  typedef struct { int n; int w; st_E arr [3]; } st_Cfg;

  function automatic int fB();           // B: a struct local with a member store
    st_Cfg c;
    c.n = 4;
    return c.n;
  endfunction
  localparam int B = fB();

  function automatic st_Cfg blank();
    st_Cfg z = '{default: 0};
    return z;
  endfunction
  function automatic int fC();           // C: nested member and element stores
    st_Cfg c = blank();
    c.arr[1].a = 7;
    c.arr[2] = '{a:5, b:6};
    c.w = 9;
    return c.arr[1].a + c.arr[2].b + c.w;     // 7 + 6 + 9 = 22
  endfunction
  localparam int C = fC();

  function automatic st_Cfg fD();        // D: a struct as the return value
    st_Cfg c = blank();
    c.n = 3;
    return c;
  endfunction
  localparam st_Cfg D = fD();
  localparam int Dn = D.n;
endpackage
module top;
  if (p::B == 4)   begin : la_B end
  if (p::C == 22)  begin : la_C end
  if (p::Dn == 3)  begin : la_D end
endmodule
