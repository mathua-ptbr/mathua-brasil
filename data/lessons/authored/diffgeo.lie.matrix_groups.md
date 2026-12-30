# Grupos de Lie matriciais

Grupos de Lie matriciais são subgrupos fechados de grupos lineares gerais. Eles combinam estrutura de variedade diferenciável com a multiplicação do grupo, e suas dimensões são calculadas a partir de restrições matriciais.

## Definição

Um grupo de Lie matricial é um subgrupo fechado $G\subseteq\mathrm{GL}(n,\mathbb R)$ ou $\mathrm{GL}(n,\mathbb C)$ munido da topologia induzida e de estrutura de variedade diferenciável. Os exemplos padrão são $\mathrm{GL}(n,\mathbb R)$, $\mathrm{SL}(n,\mathbb R)=\{A:\det A=1\}$, $\mathrm{O}(n)=\{A:A^TA=I\}$, $\mathrm{SO}(n)=\{A\in\mathrm{O}(n):\det A=1\}$, $\mathrm{U}(n)=\{A:A^*A=I\}$, $\mathrm{SU}(n)=\{A\in\mathrm{U}(n):\det A=1\}$ e o grupo de Heisenberg das matrizes triangulares superiores com entradas diagonais iguais a 1. A diferenciabilidade da multiplicação e da inversão vale porque são operações racionais restritas ao subgrupo fechado.

## Teorema e demonstração

**Teorema.** Teorema do subgrupo fechado de Cartan: todo subgrupo fechado $G\subseteq\mathrm{GL}(n,\mathbb R)$ é um subgrupo de Lie mergulhado. Sua álgebra de Lie é
$$\mathfrak g=\{X\in M_n(\mathbb R):\exp(tX)\in G\text{ para todo }t\in\mathbb R\},$$
um subespaço vetorial fechado sob o comutador de matrizes. As dimensões são
$$\dim\mathrm{GL}(n,\mathbb R)=n^2,\quad \dim\mathrm{SL}(n,\mathbb R)=n^2-1,$$
$$\dim\mathrm{U}(n)=n^2,\quad \dim\mathrm{SU}(n)=n^2-1,\quad \dim\mathrm{SO}(n)=\dim\mathrm{O}(n)=\frac{n(n-1)}2.$$
O grupo $\mathrm{O}(n)$ tem duas componentes conexas distinguidas pelo sinal do determinante, enquanto $\mathrm{SO}(n)$ é a componente da identidade.

**Esboço da demonstração.** A demonstração aplica o teorema da função implícita às equações matriciais que definem os grupos. Para $\mathrm{SL}(n)$, o determinante é uma submersão na identidade com derivada $\operatorname{tr}$ nos espaços tangentes de matrizes, de modo que o conjunto de nível $\det=1$ tem dimensão $n^2-1$. Para $\mathrm{O}(n)$, a aplicação $A\mapsto A^TA$ é uma submersão perto de $I$ sobre as matrizes simétricas, cujo espaço tem dimensão $n(n+1)/2$; logo $\dim\mathrm{O}(n)=n^2-n(n+1)/2=n(n-1)/2$. O grupo unitário é o conjunto fixo da conjugação e da transposição no contexto complexo e tem dimensão real $n^2$, com o nível do determinante cortando uma dimensão real para $\mathrm{SU}(n)$. A álgebra de Lie é o espaço tangente na identidade; derivando as equações que definem os grupos, mostra-se que ela consiste em matrizes de traço nulo para $\mathrm{SL}(n)$, matrizes antissimétricas para $\mathrm{SO}(n)$ e matrizes anti-hermitianas de traço nulo para $\mathrm{SU}(n)$, com o comutador preservando essas condições. O determinante é contínuo e seus valores não nulos formam $\mathbb R^\times$ em duas componentes, e toda matriz ortogonal com determinante positivo é ligada à identidade por um caminho de rotações.

## Exemplo resolvido

Para $n=3$, a dimensão de $\mathrm{SO}(3)$ é
$$\frac{3\cdot2}{2}=3,$$
e a dimensão de $\mathrm{SU}(3)$ é $3^2-1=8$. O grupo $\mathrm{SU}(2)\cong S^3$ tem dimensão 3 e é simplesmente conexo, enquanto $\mathrm{SO}(3)\cong\mathbb{RP}^3$ tem dimensão 3 com grupo fundamental $\mathbb Z_2$. O centro de $\mathrm{SU}(2)$ é $\{\pm I\}$, de ordem 2; para $\mathrm{SU}(n)$ em geral, o centro consiste nas matrizes escalares $\lambda I$ com $\lambda^n=1$, um grupo cíclico de ordem $n$.

## Contraexemplo

Tome o subgrupo denso $H=\{(\theta,\alpha\theta)\in T^2:\theta\in\mathbb R\}$ com $\alpha$ irracional. Ele é um subgrupo abstrato e é abstratamente isomorfo a $\mathbb R$, mas não é fechado em $T^2$: seu fecho é todo o $T^2$. Com a topologia induzida, ele não é um subgrupo de Lie de $T^2$ no sentido de subgrupo fechado. O grupo $\mathrm{GL}(n,\mathbb Q)$ é outro subgrupo denso e não fechado de $\mathrm{GL}(n,\mathbb R)$.

## Erros comuns

Nem todo subgrupo de um grupo matricial é um subgrupo de Lie fechado com a topologia induzida; é preciso que seja fechado ou próprio. Além disso, $\mathrm{O}(n)$ tem dimensão $n(n-1)/2$ por componente, e não $n^2$, e tem duas componentes conexas em vez de uma quando $n\ge1$.

## Conceitos relacionados

Baseia-se nas definições de grupo, matrizes e atlas diferenciáveis. Leva a grupos de Lie abstratos, álgebras de Lie e à aplicação exponencial.
