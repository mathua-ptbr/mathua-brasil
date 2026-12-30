# Resseguro de stop-loss agregado e caudas pesadas

O resseguro de stop-loss agregado protege uma seguradora quando os sinistros anuais totais excedem uma franquia agregada. Diferentemente do excesso de sinistro por sinistro, o stop-loss se preocupa com a variabilidade da soma agregada, e não com sinistros individuais grandes. A transformada de stop-loss $\mathrm{E}[(S-A)_+]$ está ligada à média e ao valor esperado limitado de $S$ e também é a base para o TVaR e para a análise de risco de caudas mais pesadas.

## Recuperação de stop-loss agregado para agregado exponencial

Para a perda agregada $S$ e a franquia $A\ge0$, o pagamento de stop-loss é $(S-A)_+=\max(S-A,0)$ e o prêmio de stop-loss é $\mathrm{E}[(S-A)_+]$. Se $S$ é exponencial com média $\mu$, a propriedade sem memória fornece $\mathrm{E}[(S-A)_+]=\mu e^{-A/\mu}$. Com $\mu=500{,}000$ e $A=100{,}000$, a recuperação esperada é $500{,}000e^{-0.2}=409{,}365.31$. O agregado exponencial é ilustrativo de um caso tratável de cauda leve; as distribuições reais de sinistros agregados podem ter caudas superiores muito mais pesadas e valores de stop-loss maiores.

## Valor esperado limitado a partir de um prêmio de stop-loss

A identidade de stop-loss relaciona o prêmio ao valor esperado limitado: $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$. Assim, se a perda agregada esperada bruta é $E[S]=500{,}000$ e o prêmio de stop-loss na franquia $A$ é $80{,}000$, o valor esperado limitado é $500{,}000-80{,}000=420{,}000$. Essa identidade é exata para qualquer distribuição de perdas não negativa ou integrável e não exige uma forma exponencial; ela constitui a base para construir tabelas de stop-loss a partir de valores esperados limitados.

## Recuperação de stop-loss em uma perda agregada de dois pontos

Para uma perda agregada de dois pontos que é igual a 0 com probabilidade $p_0$ e $L$ com probabilidade $1-p_0$, e uma franquia $A$ com $0<A<L$, o pagamento de stop-loss é zero no primeiro estado e $L-A$ no segundo estado. Portanto, $\mathrm{E}[(S-A)_+]=(1-p_0)(L-A)$. Com $p_0=0.30$, $L=100{,}000$ e $A=20{,}000$, a recuperação esperada é $0.70(80{,}000)=56{,}000$. Esse exemplo discreto simples mostra como o stop-loss depende da probabilidade da cauda superior e do valor da perda acima da franquia.

## Definição e notação

Para uma variável aleatória de perda agregada $S$ e franquia $A\ge0$, o pagamento de stop-loss é $Y=(S-A)_+=\max(S-A,0)$ e o prêmio de stop-loss é $\mathrm{E}[(S-A)_+]$. A identidade de stop-loss é $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$, em que $\mathrm{E}[S\wedge A]$ é o valor esperado limitado em $A$. Para $S$ exponencial com média $\mu>0$, $\mathrm{E}[(S-A)_+]=\mu e^{-A/\mu}$. Para $S=0$ com probabilidade $p_0$ e $S=L$ com probabilidade $1-p_0$, o prêmio é $(1-p_0)(L-A)$ quando $0<A<L$. As identidades exigem esperanças finitas ou esperanças truncadas.

## Hipóteses e escopo

- O tratado responde a perdas anuais agregadas acima da franquia $A$, sem limite por sinistro, a menos que um limite agregado separado seja especificado.
- $S$ é uma variável aleatória não negativa e integrável; as distribuições exponencial e de dois pontos são modelos ilustrativos específicos com parâmetros positivos.
- A franquia $A$ é determinística e conhecida de antemão, e nenhum prêmio de restabelecimento ou limite agregado modifica a função de pagamento básica.
- O valor esperado limitado $\mathrm{E}[S\wedge A]$ existe sempre que $\mathrm{E}[S]$ é finito, pois $0\le S\wedge A\le S$.

## Dedução

Ponto a ponto, para qualquer $s$ não negativo, $s=(s\wedge A)+(s-A)_+$, pois quando $s\le A$ o segundo termo é zero e quando $s>A$ o primeiro termo é $A$ e o segundo é $s-A$, somando $s$. Tomando as esperanças, obtém-se $\mathrm{E}[S]=\mathrm{E}[S\wedge A]+\mathrm{E}[(S-A)_+]$, que se rearranja para a identidade de stop-loss. Para $S$ exponencial com média $\mu$, $\mathrm{E}[(S-A)_+]=\int_A^\infty(s-A)\mu^{-1}e^{-s/\mu}\,ds=\mu e^{-A/\mu}$ pela propriedade sem memória. Para a distribuição de dois pontos, condicionar aos dois resultados fornece $p_0\max(0-A,0)+(1-p_0)\max(L-A,0)=(1-p_0)(L-A)$ quando $0<A<L$.

## Exemplo resolvido

Tome a perda agregada exponencial com média $\mu=500{,}000$ e franquia $A=100{,}000$. A recuperação esperada de stop-loss é $500{,}000e^{-100000/500000}=500{,}000(0.818731)=409{,}365.31$. Se, em vez disso, a média bruta é $E[S]=500{,}000$ e o prêmio de stop-loss na franquia $A$ é $80{,}000$, o valor esperado limitado em $A$ é $E[S\wedge A]=500{,}000-80{,}000=420{,}000$. Para uma perda agregada de dois pontos com $p_0=0.30$, $L=100{,}000$ e franquia $A=20{,}000$, a recuperação esperada é $(1-0.30)(100{,}000-20{,}000)=0.70(80{,}000)=56{,}000$. Como verificação, se $A=0$ a fórmula de dois pontos fornece $0.70(100{,}000)=70{,}000$, coincidindo com a média menos o estado zero.

## Contraexemplo

A fórmula de stop-loss exponencial é altamente sensível à hipótese de cauda e não é um padrão seguro para perdas agregadas de cauda pesada. Se $S$ segue uma distribuição de Pareto com índice de cauda $\alpha$ próximo de um, o prêmio de stop-loss $\mathrm{E}[(S-A)_+]$ pode ser muito maior que a fórmula exponencial com a mesma média e, para caudas de média infinita, o prêmio de stop-loss é infinito para toda idade de entrada. Outra falha é usar a identidade $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$ quando $\mathrm{E}[S]$ é infinito; ambos os lados podem ser infinitos ou indefinidos e a subtração não é válida. Por fim, aplicar uma fórmula de XL por sinistro a um tratado de stop-loss agregado ignora a soma e subestima os efeitos de variância quando ocorrem muitos sinistros moderados.

## Erro comum

Um erro comum é usar $\mathrm{E}[S]-A$ para o prêmio de stop-loss sem limitar a zero, o que pode produzir um prêmio negativo sempre que $A>\mathrm{E}[S]$. Outro erro é misturar a fórmula de dois pontos com uma franquia acima de $L$: quando $A\ge L$ o pagamento é zero, e não $(1-p_0)(L-A)$, que seria negativo. Na identidade, os estudantes às vezes subtraem o valor esperado limitado do lado errado ou usam $\mathrm{E}[S\wedge A]$ como o próprio pagamento de stop-loss; o pagamento de stop-loss é a diferença entre a média e o valor esperado limitado. Por fim, tratar a média exponencial $\mu$ como a variância ou substituir $\mu^2$ na fórmula altera o resultado por um fator da escala.

## Conceitos relacionados

Esta aula se baseia em Resseguro de quota-parte e excesso de sinistro e na classe Ab0 e recursão de Panjer para sinistros agregados. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
