// lrm: 13.3
// expect: pass
// A prototype may leave out the name and the type of an argument that is only var (Annex A.2.7 footnote 28).
class C;
  extern function int f(var);
  extern function int k(var, var);
  extern function int l(logic a, var);
  extern function int j(var [3:0]);
  extern function int q(ref static var);
endclass
function int C::f(var a); return 0; endfunction
function int C::k(var a, var b); return 0; endfunction
function int C::l(logic a, var b); return 0; endfunction
function int C::j(var [3:0] a); return 0; endfunction
function int C::q(ref static var a); return 0; endfunction
