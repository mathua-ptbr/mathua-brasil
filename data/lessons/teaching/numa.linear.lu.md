# Fatoração LU

**Fatoração LU:** escrever a matriz como o produto de uma matriz triangular inferior por uma matriz triangular superior, de modo que a mesma eliminação possa ser reutilizada para muitos lados direitos.

## Separando a eliminação dos dados

A eliminação de Gauss é uma sequência de operações elementares sobre as linhas que transforma a matriz em uma matriz triangular superior. Registrar os multiplicadores em uma matriz triangular inferior transforma esse processo em uma fatoração da matriz original. Uma vez conhecidos os fatores, um novo lado direito é resolvido por duas substituições triangulares baratas, em vez de uma nova eliminação.

## Resolvido: o multiplicador

O multiplicador que zera a entrada abaixo do pivô é essa entrada dividida pelo pivô. Para uma matriz cuja primeira entrada é dois e cuja entrada inferior esquerda é quatro, o multiplicador é dois. Cada multiplicador é exatamente uma entrada do fator triangular inferior, de modo que a fatoração é lida diretamente da eliminação, em vez de calculada separadamente.

## Resolvendo e fatorando novamente

Com a fatoração em mãos, a resolução consiste em uma substituição direta com o fator inferior, seguida de uma substituição inversa com o fator superior. O pivoteamento intercala trocas de linhas com os fatores, produzindo uma fatoração permutada na qual o fator inferior continua triangular. A fatoração custa o mesmo que uma eliminação e compensa quando muitos lados direitos compartilham a mesma matriz.
