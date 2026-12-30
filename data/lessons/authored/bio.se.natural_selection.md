# Dinâmica de seleção haploide e diploide

A seleção natural altera as frequências alélicas quando os genótipos diferem em viabilidade ou fertilidade. Em organismos haploides, a resposta à seleção é uma reponderação direta pela aptidão. Em organismos diploides, a dominância torna a dinâmica mais rica: a seleção direcional fixa um alelo, a sobredominância mantém um polimorfismo estável e a subdominância cria um limiar instável.

## Hipóteses do modelo

Considere um único locus com dois alelos e aptidões genotípicas constantes, sem mutação, sem migração, sem deriva (população infinita) e gerações não sobrepostas. Para haploides, sejam os alelos 1 e 2 com frequências $p$ e $1-p$ antes da seleção e aptidões $w_1,w_2>0$; após a seleção, $p'=\frac{pw_1}{pw_1+(1-p)w_2}$. Para diploides, sejam as aptidões genotípicas $w_{AA}$, $w_{Aa}$ e $w_{aa}$ com acasalamento aleatório, de modo que as frequências genotípicas antes da seleção são $p^2,2pq,q^2$. A aptidão é a viabilidade do zigoto ao adulto; a seleção é por viabilidade ou fecundidade atuando antes do acasalamento aleatório na geração seguinte.

## Dinâmica de seleção haploide

Em haploides, a frequência do alelo 1 após a seleção é $p'=\frac{pw_1}{p w_1+(1-p)w_2}$, em que o denominador $\bar w=pw_1+(1-p)w_2$ é a aptidão média. A variação da frequência alélica é $\Delta p=p'-p=\frac{p(1-p)(w_1-w_2)}{\bar w}$. Se $w_1>w_2$, então $\Delta p>0$ e o alelo 1 aumenta até a fixação; se $w_1<w_2$, ele diminui até a perda. A seleção para nas fronteiras $p=0$ e $p=1$, onde o termo de polimorfismo $p(1-p)$ se anula. A dinâmica é monótona em $p$ e o alelo com maior aptidão acaba se fixando. O fator $p(1-p)$ mostra que a variação por seleção é lenta quando um alelo é raro ou comum.

## Sobredominância diploide e equilíbrio

Com vantagem do heterozigoto, sejam $w_{AA}=1-s$, $w_{Aa}=1$ e $w_{aa}=1-t$ com $s,t\in(0,1)$. A aptidão média é $\bar w=p^2(1-s)+2p(1-p)+(1-p)^2(1-t)$, que se simplifica para $1-sp^2-t(1-p)^2$. A variação da frequência alélica é $\Delta p=\frac{p(1-p)}{\bar w}[(w_{AA}-w_{Aa})p+(w_{Aa}-w_{aa})(1-p)]$. Substituindo as aptidões, obtém-se $\Delta p=\frac{p(1-p)}{\bar w}[(-s)p+t(1-p)]$. O equilíbrio interior exige $-sp+t(1-p)=0$, logo $p^*=\frac{t}{s+t}$ e $1-p^*=\frac{s}{s+t}$. O equilíbrio é estável porque o colchete é positivo para $p<p^*$ e negativo para $p>p^*$; a sobredominância mantém ambos os alelos. Se $s=t$, então $p^*=1/2$.

## Dedução

### Aptidão média sob seleção

A aptidão média no modelo diploide é $\bar w=p^2 w_{AA}+2p(1-p)w_{Aa}+(1-p)^2w_{aa}$. Para a sobredominância com $w_{AA}=1-s$, $w_{Aa}=1$ e $w_{aa}=1-t$, isso é $\bar w=1-s p^2-t(1-p)^2$. No equilíbrio $p^*=t/(s+t)$, a aptidão média atinge um máximo local sob seleção por viabilidade, pois a aptidão média aumenta sempre que a seleção atua (teorema fundamental de Fisher nesse cenário simples de um locus). Na seleção direcional, em que um homozigoto tem a maior aptidão, a aptidão média aumenta monotonicamente até o genótipo mais apto, exceto no equilíbrio mutação-seleção. A quantidade $\bar w$ também fornece o denominador de normalização na recorrência das frequências genotípicas após a seleção.

## Exemplo resolvido

Tome as aptidões haploides $w_1=1,2$ e $w_2=0,8$ com $p=0,3$ inicial. Então $\bar w=0,3\cdot 1,2+0,7\cdot 0,8=0,36+0,56=0,92$ e $p'=0,36/0,92\approx 0,3913$, de modo que o alelo 1 aumenta porque $w_1>w_2$. Para a sobredominância diploide com $s=0,2$, $t=0,3$ e $p=0,4$, o equilíbrio é $p^*=0,3/(0,2+0,3)=0,6$. A aptidão média com $q=0,6$ é $\bar w=1-0,2(0,16)-0,3(0,36)=1-0,032-0,108=0,86$. No equilíbrio $p=0,6$ e $q=0,4$, a aptidão média é $1-0,2(0,36)-0,3(0,16)=1-0,072-0,048=0,88$, maior do que em $p=0,4$.

## Contraexemplo e limitações

Aptidões constantes ignoram a seleção dependente de frequência, comum em interações hospedeiro-patógeno e na seleção sexual; com dependência de frequência, as fórmulas simples de equilíbrio falham. A sobredominância também ignora a carga de mutação e a deriva em populações finitas, que podem fixar um alelo mesmo sob seleção balanceadora. A aptidão média aumenta sob seleção por viabilidade apenas quando as aptidões são constantes; se a aptidão depende da densidade ou da frequência, a aptidão média não precisa aumentar a cada geração. Por fim, a recorrência de um locus com dois alelos pressupõe acasalamento aleatório; a endogamia altera as frequências genotípicas e retarda ou impede a recorrência simples baseada em Hardy-Weinberg.

### Erro comum

Os estudantes frequentemente escrevem a aptidão média para a sobredominância como $1-s p-t(1-p)$ em vez de $1-s p^2-t(1-p)^2$, esquecendo que os coeficientes de seleção multiplicam as frequências dos homozigotos. Outro erro é estabelecer a condição de equilíbrio usando frequências alélicas em vez de diferenças de aptidão genotípica: $\Delta p=0$ dá $p^*=t/(s+t)$, não $s/(s+t)$. Por fim, podem pensar que o genótipo mais apto se fixa sob sobredominância; os heterozigotos têm a maior aptidão, então nenhum homozigoto se fixa.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Hardy-Weinberg. Ela leva ao equilíbrio mutação-seleção, à teoria dos jogos evolutiva e à evolução da cooperação.
