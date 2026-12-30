# Dinâmica do mutualismo obrigatório e facultativo

O mutualismo ocorre quando cada uma de duas espécies aumenta o crescimento ou a sobrevivência da outra. Um mutualista facultativo pode persistir sozinho, enquanto um mutualista obrigatório não pode sobreviver sem seu parceiro. Modelos lineares de mutualismo mostram dois resultados qualitativamente diferentes: coexistência estável quando o produto dos coeficientes de benefício é menor que um e crescimento descontrolado ilimitado quando ele é maior que um.

## Hipóteses do modelo

Sejam $N_1,N_2\ge 0$ as densidades dos parceiros. O mutualismo facultativo é modelado por $\dot N_1=r_1 N_1(1-N_1/K_1+\beta_{12}N_2/K_1)$ e $\dot N_2=r_2 N_2(1-N_2/K_2+\beta_{21}N_1/K_2)$ com $r_i,K_i>0$ e $\beta_{ij}\ge 0$. O benefício é linear na densidade do parceiro e é somado à autolimitação logística. O mutualismo obrigatório modifica o benefício ou remove o termo de crescimento positivo de cada espécie isolada, de modo que cada espécie declina quando seu parceiro está ausente. Os parâmetros são constantes e o espaço é homogêneo.

## Equações do mutualismo facultativo

No mutualismo facultativo, o crescimento per capita da espécie 1 é $r_1(1-N_1/K_1+\beta_{12}N_2/K_1)$. A autolimitação entra como $-N_1/K_1$, enquanto o benefício do parceiro entra como $+\beta_{12}N_2/K_1$. Se $N_2=0$, a espécie 1 ainda cresce logisticamente em direção a $K_1$ quando $0<N_1<K_1$, logo é facultativo. Em densidades baixas, a isóclina de crescimento zero da espécie 1 é $N_1=K_1+\beta_{12}N_2$, que tem inclinação positiva: mais parceiro aumenta a densidade na qual a espécie 1 para de crescer. A espécie 2 tem a isóclina análoga de inclinação positiva $N_2=K_2+\beta_{21}N_1$.

## Dedução

### Condições de coexistência e de crescimento descontrolado

Resolvendo as duas isóclinas $N_1-\beta_{12}N_2=K_1$ e $N_2-\beta_{21}N_1=K_2$, obtém-se $N_1^*=\frac{K_1+\beta_{12}K_2}{1-\beta_{12}\beta_{21}}$ e $N_2^*=\frac{K_2+\beta_{21}K_1}{1-\beta_{12}\beta_{21}}$. Quando $\beta_{12}\beta_{21}<1$, o denominador é positivo e o equilíbrio de coexistência existe. A estabilidade linear do equilíbrio interior é regida pelo jacobiano, cujo determinante é positivo e proporcional a $1-\beta_{12}\beta_{21}$; para $\beta_{12}\beta_{21}<1$, o equilíbrio é estável quando os $\beta_{ij}$ não são muito grandes em relação às razões $r_i$, e a condição sobre o produto é o limiar padrão de crescimento descontrolado do modelo linear. Quando $\beta_{12}\beta_{21}>1$, o denominador é negativo, as isóclinas divergem e o modelo linear prevê crescimento descontrolado, pois o reforço mutualístico supera a autolimitação. Quando o produto é igual a um, o sistema é degenerado; nesse caso, é necessária saturação não linear para limitar a população.

## Mutualismo obrigatório e limiares de Allee

No mutualismo obrigatório, cada espécie tem crescimento negativo quando seu parceiro está ausente. Um modelo mínimo adiciona uma taxa de mortalidade basal positiva ou multiplica o crescimento por termos dependentes do parceiro, por exemplo $\dot N_1=r_1N_1(-a_1+\beta_{12}N_2)(1-N_1/K_1)$ com $a_1>0$. Quando $N_2=0$, a espécie 1 declina em direção à extinção. Um limiar positivo de sobrevivência exige $N_2>a_1/\beta_{12}$, e a espécie 2 exige $N_1>a_2/\beta_{21}$. As duas nulclinas podem se intersectar em um limiar positivo instável e em um equilíbrio positivo estável, de modo semelhante a um efeito Allee de duas espécies. Densidades pequenas do parceiro abaixo do limiar levam à extinção conjunta, enquanto densidades maiores sustentam a persistência. Isso explica por que introduzir apenas um parceiro obrigatório não consegue estabelecer o mutualismo.

## Exemplo resolvido

Tome $r_1=0.5$, $r_2=0.4$, $K_1=100$, $K_2=80$, $\beta_{12}=0.4$ e $\beta_{21}=0.3$. Então $\beta_{12}\beta_{21}=0.12<1$. O equilíbrio de coexistência é $N_1^*=\frac{100+0.4\cdot 80}{1-0.12}=\frac{132}{0.88}=150$ e $N_2^*=\frac{80+0.3\cdot 100}{0.88}=\frac{110}{0.88}=125$. Ambas as espécies excedem suas capacidades de suporte sem parceiro $K_i$, pois os benefícios mutualísticos elevam as densidades de equilíbrio acima dos níveis de cada espécie isolada. Se $\beta_{12}=2$ e $\beta_{21}=0.6$, o produto é $1.2>1$ e o modelo linear não tem equilíbrio de coexistência positivo, prevendo crescimento descontrolado.

## Contraexemplo e limitações

O modelo linear de mutualismo é estruturalmente irrealista além de $\beta_{12}\beta_{21}=1$, pois populações reais não podem crescer sem limite. A saturação dos benefícios, o controle por predadores ou a limitação de recursos precisam ser adicionados para fechar o modelo. Ele também não inclui aproveitadores ou escolha de parceiro, o que pode erodir o mutualismo ao longo do tempo evolutivo. Por fim, ajustar $\beta_{ij}$ a partir de densidades de campo em um único equilíbrio é não identificável: muitas combinações de parâmetros produzem o mesmo $N_i^*$ com propriedades de estabilidade diferentes.

### Erro comum

Os estudantes frequentemente pensam que o mutualismo sempre aumenta ambas as populações indefinidamente, desde que $\beta_{ij}>0$. A condição sobre o produto mostra que a coexistência linear estável exige $\beta_{12}\beta_{21}<1$; caso contrário, a realimentação positiva domina. Outro erro é aplicar as mesmas equações a mutualistas obrigatórios permitindo uma capacidade de suporte positiva sem parceiro: obrigatório significa que o crescimento de cada espécie isolada deve ser negativo, não zero nem positivo.

## Conceitos relacionados

Esta aula se baseia na competição de Lotka-Volterra e no crescimento logístico. Ela se conecta a efeitos Allee, estabilidade de comunidades e estabilidade evolutiva da cooperação.
