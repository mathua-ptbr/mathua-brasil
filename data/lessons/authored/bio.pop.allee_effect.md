# Efeito Allee e limiares de extinção

Em densidades muito baixas, os indivíduos podem ter dificuldade para encontrar parceiros ou cooperadores, de modo que o crescimento per capita diminui em vez de atingir seu máximo. Um efeito Allee forte cria um limiar instável abaixo do qual a população decai até a extinção; um efeito Allee fraco retarda o crescimento em baixa densidade sem produzir um limiar positivo de extinção. Essas ideias explicam por que pequenas populações introduzidas podem fracassar e por que a recuperação após a sobre-exploração pode ser lenta.

## Hipóteses do modelo

Considere um modelo contínuo de uma única espécie $dN/dt = g(N)$ com $N \ge 0$. Um efeito Allee forte significa $g(N)<0$ para $0<N<A$, $g(A)=0$ em um limiar $A>0$, $g(N)>0$ para $A<N<K$ e $g(K)=0$ na capacidade de suporte $K>A$. Um efeito Allee fraco tem $g(N)>0$ para todo $N>0$ pequeno, mas $g(N)/N$ aumentando inicialmente. Não se incluem migração, estrutura etária nem extinção estocástica.

## Modelo de crescimento com efeito Allee forte

Um modelo padrão de efeito Allee forte é $\frac{dN}{dt}=rN\left(\frac{N}{A}-1\right)\left(1-\frac{N}{K}\right)$ com $0<A<K$ e $r>0$. Seus equilíbrios são $N=0$, $N=A$ e $N=K$. Para $0<N<A$ o fator $N/A-1$ é negativo enquanto $1-N/K$ é positivo, então o crescimento é negativo. Para $A<N<K$ ambos os fatores são positivos e o crescimento é positivo. Acima de $K$ a sobrecompensação torna o crescimento negativo. O limiar $A$ é um equilíbrio instável que separa a bacia de extinção da bacia de persistência.

## Limiar de extinção e bacias de atração

Linearizar $g(N)=rN(N/A-1)(1-N/K)$ em um equilíbrio revela a estabilidade. Em $N=0$ a expansão para $N$ pequeno é $g(N)\approx -rN$, então 0 é localmente estável. Em $N=A$ a derivada é $g'(A)=rA(A/A-1)(-1/K)+rA(1/A)(1-A/K)=r(1-A/K)>0$, então $A$ é instável. Em $N=K$ a derivada é $g'(K)=rK(K/A-1)(-1/K)=-r(K/A-1)<0$, então $K$ é localmente estável. Assim, populações iniciais abaixo de $A$ decaem para 0 mesmo que $K$ seja grande, enquanto populações iniciais acima de $A$ crescem em direção a $K$. Uma pequena perturbação que empurra $N$ através de $A$ muda o destino de longo prazo.

## Dedução

### Densidade de crescimento máximo e efeito Allee fraco

Para o modelo de efeito Allee forte, o crescimento total não é máximo em $K/2$ quando $A>0$. Derivando $h(N)=N(N/A-1)(1-N/K)$ obtém-se $h'(N)=0$ equivalente a $3N^2-2(A+K)N+AK=0$. A raiz maior é $N_*=\frac{A+K+\sqrt{A^2-AK+K^2}}{3}$, que está entre $A$ e $K$ e é a densidade de crescimento absoluto máximo. Quando $A\to 0$ essa raiz se aproxima de $2K/3$ para a forma cúbica com o fator $(N/A-1)$ substituído pelo fator linear limite, enquanto para o limite logístico padrão sem o fator $N$ extra o pico é $K/2$. Um modelo de efeito Allee fraco como $dN/dt=rN(1-N/K)\frac{N+B}{B}$ com $B>0$ tem crescimento positivo para todo $N>0$, mas uma taxa per capita que aumenta com $N$ em baixa densidade, retardando a recuperação sem um limiar de extinção.

## Exemplo resolvido

Tome $r=0.2$ por dia, $A=50$ e $K=500$. Em $N=25$ o modelo dá $dN/dt=0.2\cdot 25\cdot(25/50-1)\cdot(1-25/500)=0.2\cdot 25\cdot(-0.5)\cdot(0.95)=-2.375$ indivíduos por dia, então a população decai. Em $N=200$ a taxa é $0.2\cdot 200\cdot(4-1)\cdot(1-0.4)=0.2\cdot 200\cdot 3\cdot 0.6=72$ indivíduos por dia, então ela cresce em direção a $K$. Para a densidade de crescimento máximo, $A=50$ e $K=500$ dão discriminante $A^2-AK+K^2=2500-25000+250000=227500$, então $N_*=(550+\sqrt{227500})/3\approx(550+476.96)/3\approx 342.32$, que está acima de $A$ e abaixo de $K$.

## Contraexemplo e limitações

Um erro comum e inválido é aplicar a fórmula logística a um modelo de efeito Allee forte e afirmar que a população sempre atinge $K$. Em $N=10$ no exemplo acima a população decai apesar de $K=500$. Outro uso indevido é tratar o limiar de Allee como um refúgio estável; ele é instável, então permanecer exatamente em $A$ é matematicamente possível apenas com condição inicial exata e sem ruído. Por fim, um efeito Allee fraco não tem equilíbrio instável positivo, então citar um limiar de extinção para um modelo cuja taxa de crescimento per capita permanece positiva perto de zero é incorreto.

### Erro comum

Os estudantes frequentemente confundem o limiar de Allee $A$ com a capacidade de suporte $K$ ou invertem suas estabilidades: $K$ atrai populações próximas enquanto $A$ as repele. Ao calcular $dN/dt$ eles também esquecem o fator $N$ extra em $rN(N/A-1)(1-N/K)$ e avaliam apenas a taxa per capita. Por fim, supõem que a densidade de crescimento máximo é sempre $K/2$; com um efeito Allee forte o cúbico desloca o pico para cima, em direção a $K$.

## Conceitos relacionados

Esta aula se apoia em crescimento logístico e capacidade de suporte. Ela prepara para o colapso por colheita, surtos de lagarta-do-broto-da-espruce e dinâmica de mutualismo obrigatório.
