# Números de Classe

**Número de classe:** \(h(D)\) conta as classes de ideais na ordem quadrática de discriminante \(D\); \(h(D) = 1\) exatamente quando a ordem é um DIP, logo um DFU. Gauss perguntou quais \(D\) dão 1; os nove casos fundamentais de Heegner \(-1, -2, -3, -7, -11, -19, -43, -67, -163\) encerram o lado negativo.

## Resolvido: 6 fatora de duas maneiras

Em \(\mathbb{Z}[\sqrt{-5}]\), o número 6 se decompõe duas vezes:
1. \(6 = 2 \cdot 3\), e nenhum dos fatores se decompõe mais: \(a^2+5b^2\) nunca é igual a 2 ou 3, então nenhum elemento tem norma 2 ou 3 para dividi-los.
2. Também \(6 = (1+\sqrt{-5})(1-\sqrt{-5})\): cada parêntese tem norma \(1+5 = 6\), irredutível já que as normas 2 e 3 estão ausentes.
3. As fatorações são genuinamente distintas: 2 não divide nenhum dos parênteses (os quocientes precisariam de coeficientes semi-inteiros).

Assim, a fatoração única falha: um número, duas fatorações em irredutíveis, logo o número de classe excede 1 (é 2).

## Resolvido: os inteiros gaussianos têm número de classe 1

\(\mathbb{Z}[i]\) é euclidiano sob a norma, logo um DIP:
1. Para quaisquer \(\alpha\) e \(\beta\) não nulo, arredonde \(\alpha/\beta\) para o ponto da rede mais próximo: o erro tem norma no máximo 1/2, abaixo de 1.
2. Então a divisão deixa um resto de norma estritamente menor: o algoritmo de Euclides funciona.
3. Euclidiano implica DIP implica DFU: toda fatoração em irredutíveis é única, logo \(h(-4) = 1\).

Assim, a geometria decide a aritmética: a rede quadrada é fina o suficiente para dividir com resto.

## Resolvido: a fórmula em menos 163

A fórmula do número de classe de Dirichlet liga \(h(D)\) a \(L(1,\chi_D)\):
1. Substitua \(D = -163\) (duas raízes da unidade) em \(h = (w\sqrt{|D|}/2\pi) L(1,\chi_D)\).
2. A raiz quadrada e o valor L se combinam para dar exatamente 1: o maior discriminante de Heegner.
3. Assim, o valor analítico certifica o fato algébrico: número de classe 1, fatoração única nessa ordem.

Assim, a fórmula converte análise em aritmética: um valor L prova uma afirmação sobre fatoração.
