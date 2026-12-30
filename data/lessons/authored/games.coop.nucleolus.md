# Vetores de excesso e o nucleolus

O nucleolus seleciona uma alocação única em um jogo cooperativo ao minimizar lexicograficamente a pior insatisfação coalicional. Para cada coalizão, o excesso mede quanto mais a coalizão teria recebido ao agir sozinha em comparação com sua alocação atual. O nucleolus primeiro minimiza o excesso máximo, depois o segundo maior excesso, e assim por diante, produzindo um ponto que pertence ao núcleo sempre que o núcleo é não vazio.

## Excesso de uma coalizão

Para um jogo TU $v$, uma alocação $x$ e uma coalizão $S$, o excesso é
$$e(S,x)=v(S)-\sum_{i\in S}x_i.$$
Excesso positivo significa que a coalizão pode se sair melhor sozinha e poderia bloquear $x$. Por exemplo, se uma coalizão de dois jogadores tem valor $v(S)=90$ e seus membros recebem 30 e 40, o excesso é $90-30-40=20$. Em uma alocação do núcleo, toda coalizão tem excesso no máximo zero, pois $x(S)\ge v(S)$ para todo $S$.

## Excesso do núcleo mínimo em um jogo simétrico

Em um jogo simétrico de três jogadores com valor total $V$ e valor de par $p$, a divisão igualitária atribui $V/3$ a cada jogador. Um par recebe $2V/3$, então seu excesso é
$$e_{\text{par}}=p-\frac{2V}{3}.$$
Por exemplo, com $p=60$ e $V=90$, cada jogador recebe 30, um par recebe 60, e o excesso é $60-60=0$. Se $V=75$, cada um recebe 25, um par recebe 50, e o excesso é $60-50=10>0$, mostrando que os pares estão insatisfeitos e a divisão igualitária está fora do núcleo.

## Nucleolus em jogos simétricos

O nucleolus é invariante sob permutações dos jogadores e satisfaz a eficiência. Portanto, em um jogo simétrico de $n$ jogadores com valor total $V$, ele deve dividir o excedente igualmente, dando a cada jogador
$$\phi_i^{\text{nuc}}=\frac{V}{n}.$$
Por exemplo, com $n=4$ e $V=120$, cada jogador recebe 30. Para qualquer coalizão $S$ de tamanho $k$, o excesso sob essa alocação é $v(S)-kV/n$; o nucleolus escolhe a alocação cujo vetor de excesso é lexicograficamente o menor, e a simetria força o candidato da divisão igualitária.

## Definição

Para um jogo TU $v$, uma alocação $x$ e uma coalizão $S\subseteq N$, o excesso é $e(S,x)=v(S)-x(S)$ com $x(S)=\sum_{i\in S}x_i$. Para uma imputação $x$, liste os $2^n-1$ excessos em ordem não crescente para formar o vetor de excesso. O nucleolus é a imputação que minimiza lexicograficamente esse vetor. Ele existe e é único para todo jogo TU finito, e pertence ao núcleo sempre que o núcleo é não vazio.

## Dedução

A minimização lexicográfica procede recursivamente: primeiro minimiza-se o maior excesso sobre todas as imputações, depois, entre os minimizadores, minimiza-se o segundo maior, e assim por diante até que o vetor de excesso seja único. O conjunto viável é um politopo compacto, pois as imputações satisfazem igualdades e desigualdades lineares, e o objetivo lexicográfico é contínuo, então existe um minimizador. A simetria do jogo implica que permutar os rótulos dos jogadores preserva tanto o conjunto viável quanto o vetor de excesso ordenado; logo, qualquer assimetria entre dois jogadores produz uma permutação com o mesmo objetivo; a convexidade então faz com que a alocação simétrica média também seja ótima, e a unicidade força o próprio nucleolus a ser simétrico, de modo que a divisão igualitária é o único candidato.

## Exemplo resolvido

Um jogo simétrico de três jogadores tem valor total $V=90$ e todo par tem valor $p=40$. A divisão igualitária dá 30 a cada jogador. Um par recebe 60, então seu excesso é $40-60=-20$. Um jogador isolado recebe 30 enquanto seu valor é 0, então o excesso do jogador isolado é $0-30=-30$. O excesso da grande coalizão é $90-90=0$. O vetor de excesso ordenado de forma decrescente é $(0,-20,-20,-20,-30,-30,-30)$, e a divisão igualitária é o candidato simétrico ao nucleolus.

## Contraexemplo

Quando o núcleo é vazio, o nucleolus ainda existe, mas não é uma alocação do núcleo. Em um jogo simétrico de três jogadores com valor de par $p=60$ e valor total $V=90$, a divisão igualitária dá 30 a cada jogador e excesso de par $60-60=0$, enquanto o excesso da grande coalizão é 0; se, em vez disso, $p=60$ e $V=60$, a divisão igualitária dá 20 a cada um, os pares recebem 40, e o excesso de par é $20>0$. O nucleolus minimiza o excesso máximo em 20, mas nenhuma alocação pode tornar todos os excessos não positivos, então o núcleo é vazio.

### Erro comum

Os estudantes às vezes minimizam apenas o excesso máximo e param, ou usam excesso negativo como evidência de instabilidade. Excesso positivo indica uma coalizão bloqueadora; a minimização lexicográfica exige ordenar todos os excessos e otimizar sequencialmente, não apenas verificar se o maior é zero.

## Conceitos relacionados

Esta lição se baseia em Imputações e o núcleo de um jogo coalicional.
