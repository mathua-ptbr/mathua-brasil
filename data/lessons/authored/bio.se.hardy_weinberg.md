# Equilíbrio de genótipos diploides de Hardy-Weinberg

Em uma grande população diploide com acasalamento aleatório e sem forças evolutivas, as frequências alélicas permanecem constantes e as frequências genotípicas se estabilizam, após uma geração, no quadrado das frequências alélicas. O princípio de Hardy-Weinberg é o modelo nulo da genética de populações: desvios em relação às proporções genotípicas previstas sinalizam seleção, deriva, acasalamento não aleatório, mutação ou migração.

## Hipóteses do modelo

Considere um único locus autossômico com dois alelos $A$ e $a$ em uma população diploide. Seja $p$ a frequência de $A$ e $q=1-p$ a frequência de $a$. As hipóteses são acasalamento aleatório, tamanho populacional infinito sem deriva genética, ausência de seleção, ausência de mutação, ausência de migração e segregação mendeliana em ambos os sexos com frequências alélicas iguais. Sob essas hipóteses, as frequências genotípicas são $P(AA)=p^2$, $P(Aa)=2pq$ e $P(aa)=q^2$ na geração seguinte. As proporções somam $(p+q)^2=1$.

## Dedução

### Hipóteses de Hardy-Weinberg e frequências genotípicas

Com acasalamento aleatório, os gametas que carregam $A$ e $a$ se combinam de forma independente para formar zigotos. A probabilidade de um óvulo $A$ encontrar um espermatozoide $A$ é $p^2$, dando frequência $p^2$ de $AA$. A probabilidade de $Aa$ é a soma de óvulo $A$ com espermatozoide $a$ e de óvulo $a$ com espermatozoide $A$, que é $p q+p q=2pq$. A frequência de $aa$ é $q^2$. Como $p+q=1$, as três frequências somam $p^2+2pq+q^2=1$. A frequência alélica na geração seguinte é $p'=p^2+\frac{1}{2}(2pq)=p^2+pq=p(p+q)=p$, de modo que as frequências alélicas não se alteram apenas pelo acasalamento aleatório. As proporções genotípicas atingem o equilíbrio de Hardy-Weinberg após uma geração de acasalamento aleatório, independentemente da distribuição genotípica anterior, desde que as frequências alélicas sejam iguais em ambos os sexos.

## Frequência alélica a partir das contagens genotípicas

A partir dos números observados $n_{AA}$, $n_{Aa}$, $n_{aa}$ em uma amostra de $N=n_{AA}+n_{Aa}+n_{aa}$ indivíduos diploides, cada $AA$ carrega dois alelos $A$, cada $Aa$ carrega um alelo $A$ e cada $aa$ não carrega nenhum. O número total de cópias gênicas é $2N$. Portanto, a frequência alélica estimada é $p=\frac{2n_{AA}+n_{Aa}}{2(n_{AA}+n_{Aa}+n_{aa})}$ e $q=1-p=\frac{2n_{aa}+n_{Aa}}{2N}$. Em porcentagem, isso é $100p$. A contagem de heterozigotos entra uma vez, e não duas, porque um heterozigoto carrega uma cópia de cada alelo. Esse estimador por contagem é exato para a frequência alélica da amostra e não faz nenhuma hipótese de Hardy-Weinberg, embora as proporções genotípicas esperadas sob Hardy-Weinberg só valham se as hipóteses de equilíbrio forem satisfeitas.

## Contagens genotípicas esperadas

Sob o equilíbrio de Hardy-Weinberg com frequência alélica $p$, o número esperado de homozigotos $AA$ em uma amostra de $N$ indivíduos é $Np^2$, o esperado de $Aa$ é $2Np(1-p)$ e o esperado de $aa$ é $N(1-p)^2$. Por exemplo, se $p$ é dado por mil como $p_{\text{permille}}$, então $p=p_{\text{permille}}/1000$ e a contagem esperada de $AA$ é $N(p_{\text{permille}}/1000)^2$. A porcentagem esperada de heterozigotos é $100\cdot 2p(1-p)$, que é maximizada em $p=0.5$, onde vale 50 por cento. A heterozigosidade esperada diminui em direção a zero à medida que um alelo se aproxima da fixação, porque um alelo se torna raro e a maioria dos indivíduos é homozigota. As contagens observadas podem ser comparadas com essas expectativas usando testes de aderência ou testes exatos para detectar desvios do acasalamento aleatório.

## Exemplo resolvido

Tome uma amostra de $N=200$ indivíduos diploides com $n_{AA}=60$, $n_{Aa}=100$ e $n_{aa}=40$. A frequência alélica de $A$ é $p=(2\cdot 60+100)/(2\cdot 200)=220/400=0.55$, e $q=0.45$. Sob o equilíbrio de Hardy-Weinberg, a porcentagem esperada de heterozigotos é $2(0.55)(0.45)\cdot 100=49.5$ por cento, enquanto a porcentagem observada de heterozigotos é $100/200=50$ por cento. A contagem esperada de $AA$ é $200(0.55)^2=200\cdot 0.3025=60.5$ e a contagem esperada de $aa$ é $200(0.45)^2=200\cdot 0.2025=40.5$, muito próximas das contagens observadas.

## Contraexemplo e limitações

As proporções de Hardy-Weinberg não implicam que nenhuma evolução esteja ocorrendo se as frequências alélicas forem constantes em um locus, mas as frequências genotípicas se desviarem de $p^2,2pq,q^2$. Tais desvios podem ser causados por endogamia, acasalamento preferencial, seleção atuando antes da amostragem ou mistura populacional (efeito Wahlund). Populações pequenas violam a hipótese de tamanho infinito e a deriva altera as frequências alélicas aleatoriamente a cada geração. Se as frequências alélicas diferirem entre machos e fêmeas, a população atinge as proporções de Hardy-Weinberg somente após duas gerações de acasalamento aleatório, e não uma. Por fim, a fórmula de contagem de alelos é sempre válida para a amostra, mas a fórmula de genótipos esperados é uma previsão do modelo, não uma identidade.

### Erro comum

Os estudantes frequentemente confundem a frequência alélica $p$ com a frequência genotípica e escrevem $AA=p$ em vez de $p^2$. Outro erro é contar os heterozigotos duas vezes ao calcular $p$ a partir das contagens, usando $2n_{Aa}$ em vez de $n_{Aa}$. Ao calcular a porcentagem de heterozigotos a partir de $p$, podem esquecer o fator 2 ou o fator 100, reportando $p(1-p)$ como porcentagem quando é a fração genotípica sem o fator dois. Por fim, podem pensar que o equilíbrio de Hardy-Weinberg exige que as frequências genotípicas sejam exatamente as mesmas nos pais e na prole a partir de um início arbitrário fora do equilíbrio; na verdade, uma geração de acasalamento aleatório é suficiente quando as frequências alélicas são iguais em ambos os sexos.

## Conceitos relacionados

Esta aula se baseia em probabilidade composta. Ela leva à seleção natural, à deriva de Wright-Fisher, ao equilíbrio mutação-seleção e à teoria coalescente.
