# Parâmetros de Lamé, módulo de Young e coeficiente de Poisson

O sólido elástico linear isotrópico tem duas constantes elásticas independentes. Os parâmetros de Lamé $\lambda$ e $\mu$ são convenientes porque aparecem diretamente na lei tensão-deformação e nas equações de onda elástica. O módulo de Young $E$, o coeficiente de Poisson $\nu$, o módulo de cisalhamento $G$ e o módulo de compressibilidade $K$ são combinações algebricamente equivalentes das mesmas duas constantes. Converter corretamente entre eles é essencial para comparar dados de materiais, velocidades de onda e rigidez estrutural.

## Primeiro parâmetro de Lamé e módulo de cisalhamento

Para um sólido elástico isotrópico com módulo de Young $E$ e coeficiente de Poisson $\nu$, o primeiro parâmetro de Lamé é
$$\lambda = \frac{E\nu}{(1+\nu)(1-2\nu)}.$$
Com $E = 200\text{ GPa}$ e $\nu = 0{,}30$, $\lambda = 200(0{,}30)/[(1{,}30)(0{,}40)] = 115{,}38\text{ GPa}$. O segundo parâmetro de Lamé é o módulo de cisalhamento $\mu = G = E/[2(1+\nu)] = 76{,}92\text{ GPa}$ para os mesmos valores. Um $\lambda$ positivo exige $0 < \nu < 0{,}5$; materiais auxéticos com coeficiente de Poisson negativo podem ter $\lambda$ negativo e ainda assim permanecer estáveis se $\mu > 0$ e $K > 0$.

## Módulo de Young a partir das constantes de Lamé

Invertendo as relações de Lamé, obtém-se
$$E = \frac{\mu(3\lambda + 2\mu)}{\lambda + \mu}.$$
Para $\lambda = 100\text{ GPa}$ e $\mu = 80\text{ GPa}$, $3\lambda + 2\mu = 300 + 160 = 460\text{ GPa}$ e $\lambda + \mu = 180\text{ GPa}$, logo $E = 80(460)/180 = 204{,}44\text{ GPa}$. O coeficiente de Poisson correspondente é $\nu = \lambda/[2(\lambda+\mu)] = 100/360 = 0{,}278$. Essas conversões permitem que fórmulas estruturais de vigas expressas em $E$ sejam calculadas a partir de medições sísmicas ou ultrassônicas expressas como $\lambda$ e $\mu$.

## Módulo de compressibilidade e limite de incompressibilidade

O módulo de compressibilidade é a resistência à compressão hidrostática,
$$K = \lambda + \frac{2}{3}\mu = \frac{E}{3(1-2\nu)}.$$
Para $E = 200\text{ GPa}$ e $\nu = 0{,}30$, $K = 200/[3(0{,}40)] = 166{,}67\text{ GPa}$. À medida que $\nu$ se aproxima de $0{,}50$, o denominador tende a zero e $K$ diverge, enquanto o módulo de cisalhamento $G$ permanece finito para $E$ fixo. A borracha tem $\nu$ próximo de $0{,}5$ e um módulo de compressibilidade grande em relação ao seu módulo de cisalhamento, razão pela qual a borracha é fácil de cisalhar, mas muito difícil de comprimir.

## Definições e equações governantes

A relação tensão-deformação do sólido elástico linear isotrópico é $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$, em que $\lambda$ e $\mu$ são os parâmetros de Lamé e $\delta_{ij}$ é o delta de Kronecker. O módulo de cisalhamento é igual a $\mu$. Tomando o traço, obtém-se $\sigma_{kk} = (3\lambda + 2\mu)\varepsilon_{kk}$ e, para compressão hidrostática, $\sigma_{kk} = -3p$, logo $K = \lambda + 2\mu/3$. A tração uniaxial fornece deformação axial $\varepsilon_{11} = \sigma_{11}\lambda/(\mu(3\lambda+2\mu)) + \sigma_{11}/(2\mu) = \sigma_{11}/E$ com $E = \mu(3\lambda+2\mu)/(\lambda+\mu)$. A contração lateral $\varepsilon_{22} = -\nu\varepsilon_{11}$ define o coeficiente de Poisson $\nu = \lambda/[2(\lambda+\mu)]$. Resolvendo essas duas definições simultaneamente, obtém-se $\lambda = E\nu/[(1+\nu)(1-2\nu)]$ e $\mu = E/[2(1+\nu)]$. A positividade definida da energia elástica exige $\mu > 0$ e $3\lambda + 2\mu > 0$, o que, nas variáveis $(E,\nu)$, corresponde a $E > 0$ e $-1 < \nu < 0{,}5$.

## Dedução

Tome o traço da lei de Hooke para obter $\sigma_{kk} = (3\lambda + 2\mu)\varepsilon_{kk}$. Para pressão isotrópica $\sigma_{kk} = -3p$, logo $K = -p/\varepsilon_{kk} = \lambda + 2\mu/3$. Para deduzir $E$ e $\nu$, resolva a condição de contorno uniaxial $\sigma_{22} = \sigma_{33} = 0$ para as deformações laterais em termos de $\varepsilon_{11}$. Invertendo a matriz constitutiva, obtém-se $\varepsilon_{11} = \sigma_{11}/E$ com a fórmula indicada para $E$, e $\varepsilon_{22} = -\nu\sigma_{11}/E = -\nu\varepsilon_{11}$. Substituindo $\mu$ e $\lambda$ em $E = \mu(3\lambda+2\mu)/(\lambda+\mu)$ e simplificando, obtém-se $E = 2\mu(1+\nu)$. Combinando com $\lambda = E\nu/[(1+\nu)(1-2\nu)]$, qualquer par pode ser convertido em qualquer outro. A fórmula do módulo de compressibilidade decorre de $E/[3(1-2\nu)]$, mostrando a divergência em $\nu = 0{,}5$ quando $E$ é mantido fixo.

## Exemplo resolvido

Um sólido tem $E = 200\text{ GPa}$ e $\nu = 0{,}30$. Determine $\lambda$, $\mu$ e $K$. Em seguida, converta $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$ de volta para $E$.
1. Primeiro parâmetro de Lamé: $\lambda = 200(0{,}30)/((1{,}30)(0{,}40)) = 115{,}38\text{ GPa}$.
2. Módulo de cisalhamento: $\mu = E/[2(1+\nu)] = 200/2{,}60 = 76{,}92\text{ GPa}$.
3. Módulo de compressibilidade: $K = 200/[3(0{,}40)] = 166{,}67\text{ GPa}$.
4. Módulo de Young a partir de Lamé: $E = 80(3\cdot100 + 2\cdot80)/(100+80) = 204{,}44\text{ GPa}$.
5. Verificação de consistência: $\nu = 100/(2\cdot 180) = 0{,}278$ e $E = 2\mu(1+\nu) = 160(1{,}278) = 204{,}44\text{ GPa}$.

## Contraexemplo

Um estudante define $\lambda = 0$ para um material incompressível porque ele resiste à variação de volume. Isso é o inverso: $K = \lambda + 2\mu/3$ diverge quando $\nu\to0{,}5$, enquanto $\lambda$ e $K$ tornam-se ambos grandes para $\mu$ fixo. Definir $\lambda = 0$ produz um material muito compressível com $\nu = 0$ e $K = 2\mu/3$, que não é incompressível. Outra armadilha é usar $\nu = 0{,}5$ exatamente em fórmulas com $1-2\nu$ no denominador, gerando divisão por zero em vez de tratar o limite incompressível separadamente.

## Erro comum

O erro mais comum é tratar o coeficiente de Poisson como porcentagem ou usar $G = E(1+\nu)/2$ em vez de $E/[2(1+\nu)]$. Além disso, definir $\mu$ como um módulo diferente, quando $\mu$ é o símbolo padrão para o módulo de cisalhamento e para a permeabilidade magnética em outros contextos; em elasticidade, $\mu = G$. Por fim, apresentar $\lambda$ e $\mu$ em unidades mistas, como GPa para um e MPa para o outro, invalida todas as fórmulas de conversão, a menos que sejam reconciliadas primeiro.

## Conceitos relacionados

Esta aula baseia-se em Elasticidade linear isotrópica e lei de Hooke. Ela fornece a base para as equações de Navier-Cauchy da elastodinâmica, velocidades de onda elástica e módulos efetivos de deformação plana.
