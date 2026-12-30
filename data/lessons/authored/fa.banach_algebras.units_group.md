# Grupo invertível de uma álgebra de Banach

O conjunto dos elementos invertíveis de uma álgebra de Banach com unidade forma um grupo topológico sob multiplicação. Ele é aberto e contém a bola unitária em torno da identidade, de modo que a invertibilidade local é controlada pela série de Neumann, enquanto a estrutura global reflete a topologia da álgebra.

## Bola unitária aberta em torno da identidade

Seja $\mathbb{A}$ uma álgebra de Banach com unidade e $\|1\|=1$. O **grupo das unidades** é $G(\mathbb{A})=\{u\in\mathbb{A}: u\text{ tem inverso bilateral}\}$. Se $\|1-u\|<1$, então $u=1-(1-u)$ é invertível pela série de Neumann, com $u^{-1}=\sum_{n=0}^{\infty}(1-u)^n$ e $\|u^{-1}\|\le1/(1-\|1-u\|)$. Para $\|1-u\|=a/b=108/126=6/7$ a cota é $b/(b-a)=126/18=7$. A estimativa é estrita quando a norma da série não é atingida; trata-se de uma cota superior, não de uma fórmula de igualdade. De modo mais geral, se $u$ é invertível e $\|h\|<1/\|u^{-1}\|$, então $u+h=u(1+u^{-1}h)$ é invertível porque $\|u^{-1}h\|<1$. Logo $G(\mathbb{A})$ é aberto em $\mathbb{A}$ e a inversão é contínua.

## Operação de grupo e inversas triangulares

$G(\mathbb{A})$ é um grupo com identidade 1, multiplicação herdada de $\mathbb{A}$ e inverso $u\mapsto u^{-1}$.

## Teorema

A inversão inverte produtos: $(uv)^{-1}=v^{-1}u^{-1}$ para todos $u,v\in G(\mathbb{A})$, e a aplicação $u\mapsto u^{-1}$ é contínua.

### Esboço da demonstração

Para $h$ pequeno, a identidade da resolvente $(u+h)^{-1}-u^{-1}=-(u+h)^{-1}hu^{-1}$ mostra que a inversão é contínua em $u$.

## Exemplo resolvido

Na álgebra das matrizes triangulares superiores $2\times2$, $A=\begin{pmatrix}a&b\\0&d\end{pmatrix}$ é invertível exatamente quando $a\ne0$ e $d\ne0$, e então $A^{-1}=\begin{pmatrix}1/a&-b/(ad)\\0&1/d\end{pmatrix}$. Com $a=7$, $b=168$ e $d=3$, a entrada $(1,2)$ é $-168/(7\cdot3)=-8$. Verifica-se a fórmula multiplicando $A$ pela inversa exibida e conferindo que a entrada fora da diagonal é $a(-b/(ad))+bd^{-1}=0$.

## Componentes e dimensões em dimensão finita

O grupo das unidades é um subconjunto aberto da álgebra ambiente. Para a álgebra das matrizes completas $M_n(\mathbb{R})$, o grupo $GL_n(\mathbb{R})$ tem dimensão real $n^2$, e um produto direto de $k$ cópias tem dimensão $kn^2$. Com $k=3$ e $n=29$, isso é $3\cdot29^2=2523$. Sobre $\mathbb{R}$, o grupo $GL_n(\mathbb{R})$ tem duas componentes conexas por caminhos, distinguidas pelo sinal do determinante; sobre $\mathbb{C}$, o grupo $GL_n(\mathbb{C})$ é conexo e sua dimensão real é $2n^2$. O sinal do determinante mostra que a conexidade depende do corpo e não apenas da dimensão. Em geral, $G(\mathbb{A})$ não precisa ser conexo nem fechado: para $A=\begin{pmatrix}1/n&0\\0&1\end{pmatrix}$, cada $A_n$ é invertível, mas $A_n$ converge em norma para uma matriz singular quando $n\to\infty$.

## Contraexemplo

O grupo $G(\mathbb{R})=\mathbb{R}\setminus\{0\}$ em $M_1(\mathbb{R})=\mathbb{R}$ é desconexo: 1 não pode ser ligado a $-1$ por um caminho contínuo que evite 0. Isso mostra que $G(\mathbb{A})$ não precisa ser conexo. Quanto à não invertibilidade, a sequência $A_n=\begin{pmatrix}1/n&0\\0&1\end{pmatrix}$ em $G(M_2(\mathbb{R}))$ converge para $\begin{pmatrix}0&0\\0&1\end{pmatrix}\notin G(M_2(\mathbb{R}))$, de modo que $G(\mathbb{A})$ é aberto, mas não fechado.

### Erro comum

Supor que todo elemento não nulo de uma álgebra de Banach com unidade é invertível, ou que a cota de Neumann é exata. Em $M_n$, as matrizes singulares formam um conjunto fechado e com interior vazio, enquanto em uma álgebra de Banach de dimensão infinita o grupo das unidades ainda pode deixar de ser fechado, como mostra a sequência acima. Verifique sempre a sobrejetividade de $u$ ou um critério de determinante.

## Conceitos relacionados

Esta aula se apoia em álgebras de Banach e é usada em Espectro de um elemento e Conjunto resolvente e resolvente. Ela também se conecta à aplicação exponencial e a grupos topológicos.
