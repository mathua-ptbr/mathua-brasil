# Reagrupar um número inteiro para subtrair

Subtrair um número misto de um número inteiro exige que um inteiro seja decomposto em partes fracionárias. O reagrupamento realiza esse empréstimo sem alterar o valor.

## O método

Escreva o número inteiro \(n\) como \((n - 1) + \frac{b}{b}\), em que \(b\) é o denominador da fração que está sendo subtraída. Em seguida, subtraia separadamente as partes inteiras e as partes fracionárias. Se a parte fracionária ainda for pequena demais, faça outro empréstimo da parte inteira do mesmo modo. A fração emprestada é igual a um, então o valor do minuendo nunca muda.

## Uma diferença resolvida

Calcule \(5 - 2\frac{3}{4}\). Reescreva 5 como \(4\frac{4}{4}\), depois subtraia as partes inteiras para obter 2 e as frações para obter \(\frac{1}{4}\). O resultado é \(2\frac{1}{4}\). Um caso com denominadores diferentes é \(3\frac{1}{3} - 1\frac{5}{6}\). Converta para sextos: \(3\frac{2}{6} - 1\frac{5}{6}\). Empreste um para obter \(2\frac{8}{6}\), depois subtraia para obter \(1\frac{3}{6} = 1\frac{1}{2}\).

## Conferindo o resultado

Some a diferença de volta ao subtraendo. No primeiro caso, \(2\frac{1}{4} + 2\frac{3}{4} = 5\), que é o número inteiro original. No segundo, \(1\frac{1}{2} + 1\frac{5}{6} = 1\frac{3}{6} + 1\frac{5}{6} = 3\frac{2}{6} = 3\frac{1}{3}\). As duas conferências retornam o minuendo, então o empréstimo estava correto.

Emprestar um inteiro é uma renomeação, não uma mudança de valor.
