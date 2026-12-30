# Transformada Z inversa por frações parciais e resíduos

A transformada Z inversa recupera uma sequência a partir de sua transformada racional e da região de convergência. As frações parciais decompõem a função racional em termos de primeira ordem e de polos repetidos cujas inversas causais são sequências geométricas conhecidas. De modo equivalente, os resíduos de $X(z)z^{n-1}$ enumeram os coeficientes dentro de um contorno escolhido na região de convergência.

## Definição

Para uma função racional $X(z)$ com região de convergência escolhida como um anel, a transformada Z inversa é $x[n]=\frac{1}{2\pi j}\oint_C X(z)z^{n-1}\,dz$, em que $C$ é um contorno fechado percorrido no sentido anti-horário dentro da região de convergência. A integral é igual à soma dos resíduos de $X(z)z^{n-1}$ nos polos dentro de $C$ para o $n$ correspondente. Para uma região causal $|z|>R$, todos os polos finitos estão dentro de $C$ e os termos $z/(z-p)$ se invertem para $p^nu[n]$. Um polo repetido $(z-r)^2$ no denominador produz um fator polinomial em $n$ na sequência inversa.

## Dois polos causais simples

Para $X(z)=\frac{Az}{(z-p)(z-q)}$ com $p,q$ reais distintos e região $|z|>\max(|p|,|q|)$, as frações parciais dão $X(z)=\frac{A}{q-p}\left(\frac{z}{z-q}-\frac{z}{z-p}\right)$ após ordenar $q>p$. Portanto, $x[n]=\frac{A}{q-p}(q^n-p^n)$ para $n\ge0$. O fator $q-p$ no denominador é essencial; omiti-lo infla a sequência pela separação entre os polos.

## Polos repetidos e o fator n

Para $X(z)=\frac{Az}{(z-r)^2}$ com região $|z|>|r|$, reescrevendo como $Az^{-1}/(1-rz^{-1})^2$ e expandindo a série geométrica ao quadrado, obtém-se $x[n]=Anr^{n-1}$ para $n\ge1$, com $x[0]=0$. O polo repetido introduz o fator linear $n$. O escalonamento $r^{n-1}$ em vez de $r^n$ decorre do único fator $z$ no numerador.

## Coeficientes por resíduos e frações parciais

Para $X(z)=\frac{A}{(z-p)(z-q)}$ com $p\neq q$ e região causal fora de ambos os polos, o coeficiente de $z^{-n}$ para $n\ge1$ é a soma de resíduos $x[n]=\frac{A}{p-q}(p^{n-1}-q^{n-1})$. A primeira amostra não nula está em $n=2$, pois o numerador não tem fator $z$; a transformada decai como $A/z^2$ no infinito. A mesma soma de resíduos pode ser obtida expandindo cada fração parcial de polo simples em sua série de potências causal.

## Dedução

Escreva uma fração parcial causal como $\frac{z}{z-p}$, expanda em $|z|>|p|$ como $\frac{1}{1-pz^{-1}}=\sum_{n=0}^{\infty}p^nz^{-n}$ e leia o coeficiente de $z^{-n}$. Para o produto de dois polos, elimine os denominadores e resolva para os coeficientes de $z/(z-p)$ e $z/(z-q)$; a diferença $q-p$ aparece no denominador comum. Para o polo repetido, derive ou use a série binomial $(1-x)^{-2}=\sum_{n=1}^{\infty}nx^{n-1}$ com $x=rz^{-1}$ após colocar $z^{-1}$ em evidência. A integral de resíduos é calculada fechando o contorno na região de convergência anunciada e coletando os polos envolvidos.

## Exemplo resolvido

Para $X(z)=\frac{2z}{(z-1)(z-3)}$ com região $|z|>3$, os coeficientes dão $x[2]=\frac{2}{3-1}(3^2-1^2)=\frac{2}{2}(9-1)=8$. Para $X(z)=\frac{8z}{(z-0,5)^2}$ com região $|z|>0,5$, a fórmula dá $x[3]=8\times3\times(0,5)^2=6,00$. Para $X(z)=\frac{6}{(z-1)(z-2)}$ com região $|z|>2$, em $n=3$ a fórmula dos resíduos dá $x[3]=\frac{6}{1-2}(1^2-2^2)=18$.

## Contraexemplo

A expressão racional $X(z)=z/(z-0,5)$ tem duas sequências inversas válidas, dependendo de sua região de convergência. Em $|z|>0,5$, é a sequência causal $(0,5)^nu[n]$. Em $|z|<0,5$, é a sequência à esquerda $-(0,5)^nu[-n-1]$. Escolher a região errada produz uma sequência que sequer tem o mesmo suporte da transformada, mostrando que a álgebra das frações parciais sozinha não consegue selecionar a inversa.

### Erro comum

Erros frequentes são esquecer o fator $z$ ao comparar formas do numerador, omitir o denominador de separação dos polos em frações parciais de dois polos e tratar um polo repetido como dois polos simples independentes. Verifique também o índice inicial: a mesma expressão racional, com ou sem um fator $z$ no numerador, desloca o primeiro coeficiente não nulo em uma amostra.

## Conceitos relacionados

Esta aula se apoia em Transformada Z e regiões de convergência discretas e em Resíduos e integração de contorno. Ela prepara para Equações de diferenças lineares de coeficientes constantes e Filtros digitais FIR de fase linear.
