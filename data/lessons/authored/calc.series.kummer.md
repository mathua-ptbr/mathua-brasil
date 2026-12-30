# Teste de Kummer

O teste de Kummer compara uma série com uma sequência positiva escolhida. Ele contém o teste da razão e o teste de Raabe como casos particulares e torna a comparação explícita.

## Comparação de Kummer

Escolha uma sequência positiva \(b_n\) cuja série dos inversos diverge. Para uma série de termos positivos \(a_n\), defina
\[
L=\lim_{n\to\infty}\left(b_n\frac{a_n}{a_{n+1}}-b_{n+1}\right).
\]
Se \(L>0\) a série converge. Se \(L<0\) ela diverge. A sequência de comparação é uma ferramenta, não parte da resposta, então uma \(b_n\) bem escolhida transforma um limite difícil em uma expansão curta.

O termo \(b_n a_n/a_{n+1}\) é construído para cancelar o crescimento dominante de \(b_{n+1}\). O que resta é a primeira correção, e seu sinal decide o teste.

## Sequências de comparação lineares

Tome \(b_n=cn\) e \(a_n=1/n^p\). Então
\[
b_n\frac{a_n}{a_{n+1}}=cn\left(1+\frac1n\right)^p=cn+cp+O\left(\frac1n\right).
\]
Subtraindo \(b_{n+1}=c(n+1)\) resta \(c(p-1)\). Assim, \(L=c(p-1)\), que é positivo exatamente quando \(p>1\).

Um fator logarítmico em \(b_n\) também pode ser usado. Com \(b_n=cn\ln n\) e \(a_n=1/(n(\ln n)^p)\), o mesmo cancelamento deixa \(c(p-1)\).

## Comparação com termos racionais

Um termo com um fator extra \(n+1\) no denominador se comporta como \(1/n^{p+1}\). Com \(b_n=cn\),
\[
b_n\frac{a_n}{a_{n+1}}=c\left(1+\frac1n\right)^{p-1}(n+2).
\]
Subtraindo \(c(n+1)\) resta \(cp\), então o limite é \(cp\). O deslocamento eleva o expoente efetivo em uma unidade, e o teste de Kummer registra esse aumento diretamente.
