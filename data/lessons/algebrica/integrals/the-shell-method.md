> Conteúdo adaptado de [Algebrica](https://algebrica.org/the-shell-method/), CC BY-NC 4.0

## Sempre existe um caminho

Andrew Wiles é um matemático britânico conhecido por ter provado o último teorema de Fermat. Em termos bem simples, o teorema trata das soluções da seguinte equação:

\[x^n + y^n = z^n \tag{1}\]

À primeira vista, ela parece inofensiva, mas lembre-se de que, em matemática, a complexidade de uma expressão é inversamente proporcional à simplicidade com que ela é escrita (\(E=mc^2\) lhe soa familiar?).

Fermat viveu no século XVII e, naquela época, a equação \((1)\) era amplamente conhecida. Já no século V a.C., Pitágoras a manejava com certa descontração em seu célebre teorema, que afirma que a soma dos quadrados construídos sobre os catetos de um triângulo retângulo é igual à área do quadrado construído sobre a hipotenusa.

Até aqui, nada de novo. O problema está em outro lugar.

O teorema afirma que, para \(n>2\), a equação não tem soluções inteiras positivas, apenas reais, que podem ser encontradas sem muita dificuldade. Diz-se que Fermat anotou na margem de um livro que havia encontrado uma prova de seu teorema, mas que o espaço era estreito demais para contê-la. Não sei se a história tem algum fundamento histórico, mas achei-a curiosa, então a relatei e deixei o ônus da verificação aos historiadores. De todo modo, ninguém jamais encontrou aquela prova, e o problema permaneceu aberto até a década de 1990.

Parece que Wiles tomou conhecimento do teorema de Fermat na década de 1960, e ficou tão fascinado por ele que dedicou boa parte de sua vida profissional ao assunto. Ele tinha apenas dez anos na época, idade em que a maioria das crianças ainda está lutando com a tabuada do nove. Confesso que, ao ler sobre esse episódio, minha autoestima sofreu um leve abalo. Posso garantir, porém, que as fontes que o atestam são numerosas o bastante para tornar desnecessária qualquer verificação adicional, mesmo para os leitores mais céticos.

Para encurtar a história, Wiles tentou provar o teorema quando menino e não conseguiu. Mais tarde, passou anos tentando novamente e falhou. Em 1993, anunciou que o havia resolvido, mas um dos pareceristas, Nicholas Katz, esfriou seu entusiasmo ao mostrar que o método que ele havia usado não funcionava. Dois anos depois, Wiles finalmente chegou ao fundo da questão, mudando de método e fornecendo assim o suporte necessário para a prova do teorema que o havia ocupado por tanto tempo.

Tudo isso serve para dizer que, em matemática, quase sempre existe um método que funciona, entre dezenas que não funcionam. A questão é descobrir qual. Felizmente para nós, na maioria dos problemas encontrados na escola não precisamos inventar nada, porque a maior parte do trabalho já foi feita por outros. Precisamos, sim, estar bem equipados o suficiente para identificar o método mais eficaz em termos de cálculo e de solução.

- - -

Para determinar o volume de um sólido de revolução, já apresentamos o método dos discos e o método dos anéis, que oferecem dois procedimentos computacionais simples por meio de integrais definidas em um dado intervalo.

As coisas se complicam quando o eixo de revolução não é o eixo \(x\), mas o eixo \(y\). Nesse caso, o raio das seções transversais perpendiculares ao eixo \(y\) é medido horizontalmente e, por isso, precisamos ser capazes de expressar \(x\) como função de \(y\). Em termos analíticos, temos de inverter as funções \(f\) e \(g\) que delimitam a região plana \(R\), e essa operação, na maioria das vezes, não é nada indolor.

Tomemos, por exemplo, a região entre o eixo \(x\) e a curva \(y=2x^2-x^3\) no intervalo \([0,2]\). Para aplicar o método dos anéis, teríamos de resolver uma equação cúbica em \(x\), o que não é exatamente conveniente. Como a curva não é injetora em \([0,2]\), a inversa também teria de ser construída por partes, complicando ainda mais o quadro. Essa situação é, infelizmente, bastante comum na prática, porque funções sem inversa em forma elementar são a regra, e não a exceção.

Para contornar o problema por completo, temos de mudar a maneira como decompomos o sólido. Em vez de cortá-lo em fatias perpendiculares ao eixo de revolução, imaginamo-lo formado por muitas cascas concêntricas finas, uma dentro da outra. Como uma faixa vertical é descrita diretamente pela variável \(x\), podemos calcular o volume sem reescrever a função em termos de \(y\).


## O volume de uma casca cilíndrica

Para uniformizar, montamos o problema com a mesma notação usada para os anéis. Sejam \(f\) e \(g\) duas funções contínuas em \([a,b]\), com \(0 \leq a\) e \(g(x) \leq f(x)\) para todo \(x\) no intervalo, e seja \(R\) a região plana entre os dois gráficos.

![IMG. 1](/diagrams/algebrica/the-shell-method-1.svg)


Chamamos de casca cilíndrica o sólido entre dois cilindros coaxiais de mesma altura \(h\) e raios \(r_1<r_2\). Seu volume é a diferença entre os volumes dos dois cilindros:

\[V = \pi r_2^2h - \pi r_1^2h = \pi h\left(r_2^2-r_1^2\right)\]

A expressão \(r_2^2-r_1^2\) é uma diferença de quadrados que se fatora como \((r_2+r_1)(r_2-r_1)\). Com alguns passos algébricos simples, obtemos:

\[
\begin{align}
V &= \pi h(r_2+r_1)(r_2-r_1) \\[6pt]
  &= 2\pi \cdot \frac{r_1+r_2}{2} \cdot h \cdot (r_2-r_1)
\end{align}
\]

Aqui \((r_1+r_2)/2\) é o raio médio da casca, \(h\) é sua altura e \(r_2-r_1\) é sua espessura. O volume de uma casca cilíndrica é, portanto, dado pela seguinte expressão:

\[V = 2\pi \cdot (\text{raio médio}) \cdot (\text{altura}) \cdot (\text{espessura})\]


![IMG. 2](/diagrams/algebrica/the-shell-method-2.svg)


Agora dividimos o intervalo \([a,b]\) em \(n\) subintervalos iguais de largura \(\Delta x=(b-a)/n\), determinados pelos pontos:

\[a = x_0 < x_1 < \cdots < x_n = b\]

No subintervalo genérico \([x_{k-1},x_k]\), tomamos seu ponto médio \(x_k^{*}\) como ponto de referência e consideramos a faixa vertical \(R_k\) da região situada acima desse subintervalo. Se \(\Delta x\) é pequeno, a faixa difere pouco do retângulo de base \(\Delta x\) e altura \(f(x_k^{*})-g(x_k^{*})\).

Girar esse retângulo em torno do eixo \(y\) produz exatamente uma casca cilíndrica de raio interno \(x_{k-1}\), raio externo \(x_k\) e altura \(f(x_k^{*})-g(x_k^{*})\). A escolha do ponto médio revela-se particularmente conveniente aqui, porque o raio médio da casca é precisamente:

\[\frac{x_{k-1}+x_k}{2} = x_k^{*}\]

O volume da casca segue então substituindo o raio médio \(x_k^{*}\), a altura \(f(x_k^{*})-g(x_k^{*})\) e a espessura \(\Delta x\) na fórmula obtida logo acima, o que dá:

\[\Delta V_k = 2\pi x_k^{*}\left[f(x_k^{*})-g(x_k^{*})\right]\Delta x\]

Somando as contribuições de todos os subintervalos, obtemos a seguinte aproximação para o volume do sólido:

\[V \approx \sum_{k=1}^{n} 2\pi x_k^{*}\left[f(x_k^{*})-g(x_k^{*})\right]\Delta x\]

O lado direito é uma soma de Riemann da função \(2\pi x[f(x)-g(x)]\), que é contínua em \([a,b]\) por ser um produto e uma diferença de funções contínuas. A soma, portanto, converge para a integral definida quando \(\Delta x \to 0\), e o volume do sólido torna-se:

\[V = 2\pi\int_a^b x\left[f(x)-g(x)\right] \ dx \tag{2}\]


Quando a região é limitada inferiormente pelo eixo \(x\), isto é, quando \(g\) é identicamente nula, a fórmula se reduz a:

\[V = 2\pi\int_a^b xf(x) \ dx\]

## Rotação em torno de outros eixos

Assim como no caso dos anéis, a construção não exige que o eixo de revolução seja um eixo coordenado. Apenas o raio e a altura da faixa aparecem na fórmula, de modo que basta medir o raio a partir do eixo real.

Se a rotação é em torno da reta vertical \(x=c\) com \(c \leq a\), a região está inteiramente à direita do eixo e o raio da faixa é a diferença \(x-c\). Daí obtemos que o volume é igual a:

\[V = 2\pi\int_a^b (x-c)\left[f(x)-g(x)\right] \ dx\]

Se, em vez disso, \(c \geq b\), a região está inteiramente à esquerda do eixo, as distâncias são medidas no sentido oposto e o raio passa a ser \(c-x\), logo:

\[V = 2\pi\int_a^b (c-x)\left[f(x)-g(x)\right] \ dx\]

Quando a rotação é em torno do eixo \(x\), os papéis das duas variáveis se invertem. A região precisa ser descrita na forma \(q(y) \leq x \leq p(y)\) para \(y \in [a,b]\), com \(0 \leq a\). As faixas agora são horizontais e o raio de cada uma é a ordenada \(y\), de modo que o volume é:

\[V = 2\pi\int_a^b y\left[p(y)-q(y)\right] \ dy\]

Se o eixo de revolução atravessa a região, o sólido gerado pela parte esquerda se sobrepõe ao gerado pela parte direita. A soma dos volumes das duas partes contaria então a zona comum duas vezes, e seu volume deve, portanto, ser subtraído.

## Exemplo 1

Por analogia, repetimos o exemplo já visto no verbete sobre o método dos anéis e calculamos o volume do sólido gerado pela rotação da região entre a reta \(y=x\) e a parábola \(y=x^2\) em torno do eixo \(y\).

As duas curvas se encontram quando \(x=x^2\), isto é, em \(x=0\) e \(x=1\), e no intervalo \([0,1]\) temos \(x^2 \leq x\). A reta é, portanto, a fronteira superior da região, com \(f(x)=x\), e a parábola é a fronteira inferior, com \(g(x)=x^2\).

![IMG. 4](/diagrams/algebrica/the-washer-method-4.svg)

A faixa vertical em \(x\) tem altura \(x-x^2\) e está à distância \(x\) do eixo de revolução. Usando a fórmula, obtemos:

\[
\begin{align}
V &= 2\pi\int_0^1 x\left(x-x^2\right) \ dx \\[6pt]
  &= 2\pi\int_0^1 \left(x^2-x^3\right) \ dx \\[6pt]
  &= 2\pi\left[\frac{x^3}{3}-\frac{x^4}{4}\right]_0^1 \\[6pt]
  &= 2\pi\left(\frac{1}{3}-\frac{1}{4}\right) \\[6pt]
  &= \frac{\pi}{6}
\end{align}
\]

O sólido tem, portanto, volume \(\pi/6\). O mesmo valor resultou do método dos anéis, como não poderia deixar de ser.

## Exemplo 2

Voltamos agora a uma região um pouco mais incômoda, a que fica entre o eixo \(x\) e a curva \(y=2x^2-x^3\), e a giramos em torno do eixo \(y\).

A curva se anula quando \(x^2(2-x)=0\), isto é, em \(x=0\) e \(x=2\), e em \([0,2]\) ambos os fatores são positivos, de modo que a curva fica acima do eixo. Nossas \(f\) e \(g\) são, portanto, \(f(x)=2x^2-x^3\) e \(g(x)=0\).

Quando a fórmula \((2)\) é aplicada, multiplicar a altura da faixa pelo raio \(x\) eleva o grau do polinômio em uma unidade:

\[
\begin{align}
V &= 2\pi\int_0^2 x\left(2x^2-x^3\right) \ dx \\[6pt]
  &= 2\pi\int_0^2 \left(2x^3-x^4\right) \ dx \\[6pt]
  &= 2\pi\left[\frac{x^4}{2}-\frac{x^5}{5}\right]_0^2 \\[6pt]
  &= 2\pi\left(8-\frac{32}{5}\right) \\[6pt]
  &= \frac{16\pi}{5}
\end{align}
\]

Observe o que aconteceu, porque é o ponto central do método. A cúbica que nos teria forçado a procurar uma inversa permaneceu exatamente como estava, multiplicada por \(x\), e a integral resultante é a integral de um polinômio de quarto grau, que é muito simples de calcular. O método das cascas não resolveu um problema difícil, simplesmente evitou criar um.

## Exemplo 3

Considere novamente a região entre \(y=x\) e \(y=x^2\) em \([0,1]\) do Exemplo 1, mas gire-a em torno da reta vertical \(x=2\). A região está inteiramente à esquerda do eixo, já que \(1 \leq 2\), então o raio da faixa é medido da direita para a esquerda e é igual a \(2-x\). A altura não muda, porque depende apenas das duas curvas, e permanece \(x-x^2\). O volume é, portanto:

\[V = 2\pi\int_0^1 (2-x)\left(x-x^2\right) \ dx\]

Efetuando o cálculo, obtemos:

\[
\begin{align}
V &= 2\pi\int_0^1 \left(x^3-3x^2+2x\right) \ dx \\[6pt]
  &= 2\pi\left[\frac{x^4}{4}-x^3+x^2\right]_0^1 \\[6pt]
  &= 2\pi\left(\frac{1}{4}-1+1\right) \\[6pt]
  &= \frac{\pi}{2}
\end{align}
\]

O volume obtido, igual a \(\pi/2\), é maior que o valor \(\pi/6\) obtido no Exemplo 1, pela mesma razão do exemplo correspondente com anéis. Afastar a região do eixo de revolução faz com que cada um de seus pontos descreva um círculo de raio maior, e isso produz um volume maior.

## Como escolher o método

Chegamos agora a contemplar três métodos diferentes para a mesma família de problemas, cada um com suas particularidades, e é razoável perguntar qual usar. Felizmente para nós, o critério é bastante simples.

Discos e anéis cortam a região perpendicularmente ao eixo de revolução, de modo que a variável de integração é a medida paralelamente ao eixo. As cascas cortam a região paralelamente ao eixo, de modo que a variável de integração é a medida perpendicularmente ao eixo. Em termos práticos, tudo isso pode ser resumido nos seguintes pontos:

+ Discos ou anéis são usados para uma rotação em torno do eixo \(x\) com uma região descrita por \(y=f(x)\), ou para uma rotação em torno do eixo \(y\) com uma região descrita por \(x=p(y)\)
+ Cascas são usadas para uma rotação em torno do eixo \(y\) com uma região descrita por \(y=f(x)\). O mesmo vale para uma rotação em torno do eixo \(x\) com uma região descrita por \(x=p(y)\).

Tenha sempre em mente que, ao escolher um método, deve-se preferir aquele que evita inverter as funções.

- - -

Resta um último caso, aquele em que as cascas não são apenas convenientes de montar, mas indispensáveis. Considere a região entre o eixo \(x\) e a curva \(y=\sin(x^2)\) para \(x \in [0,\sqrt{\pi}]\), girada em torno do eixo \(y\). Aplicando o método das cascas, o volume torna-se:

\[V = 2\pi\int_0^{\sqrt{\pi}} x\sin(x^2) \ dx\]

Esta é uma integral típica resolvida por substituição, fazendo \(u=x^2\), de onde \(du=2x \ dx\). A integral torna-se:

\[\pi\int_0^{\pi}\sin(u) \ du\]

O cálculo é imediato e dá \(2\pi\). Aqui o método das cascas fez a variável \(x\) aparecer na fórmula, e esse fator foi o que tornou possível a substituição. Se tivéssemos usado o método dos anéis, teríamos de inverter \(\sin(x^2)\) (que não tem inversa elementar), e teríamos ficado atolados no cálculo sem saída.
