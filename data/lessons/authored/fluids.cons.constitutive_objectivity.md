# Modelagem constitutiva e indiferença ao referencial

As equações constitutivas fecham as leis de conservação ao relacionar a tensão à deformação ou à taxa de deformação. A resposta do material não pode depender do movimento rígido do observador, o que constitui o princípio da indiferença ao referencial material. Para um fluido newtoniano, a tensão depende linearmente do tensor taxa de deformação, que é objetivo, e nunca do tensor de rotação, que depende da rotação. Para fluidos viscoelásticos, derivadas temporais objetivas, como a derivada convectada superior, são necessárias para que um fluido em rotação rígida carregue um tensor de tensões constante no referencial material.

## Tensão newtoniana a partir do tensor taxa de deformação

Um fluido newtoniano isotrópico tem tensão $\sigma_{ij} = -p\delta_{ij} + 2\mu D_{ij}$ com $D_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$. No cisalhamento com $\partial u/\partial y = 20\text{ s}^{-1}$ e $\partial v/\partial x = 10\text{ s}^{-1}$, a componente de cisalhamento é $\tau_{xy} = \mu(20+10)$. Com viscosidade $500\text{ mPa s}$, $\tau_{xy} = 0,5(30) = 15,0\text{ Pa}$. A forma simétrica garante a objetividade: substituir o campo de velocidades por outro com rotação rígida adicionada altera o tensor de rotação, mas deixa D inalterado.

## Invariantes isotrópicos e indiferença ao referencial

Uma resposta constitutiva escalar indiferente ao referencial deve ser construída a partir de invariantes objetivos do argumento tensorial. Para um tensor taxa de deformação simétrico $\mathbf{D}$, a norma $\sqrt{\mathbf{D}:\mathbf{D}}$ é inalterada por uma rotação ortogonal $\mathbf{Q}$ porque $\mathbf{Q}\mathbf{D}\mathbf{Q}^T : \mathbf{Q}\mathbf{D}\mathbf{Q}^T = \mathbf{D}:\mathbf{D}$. Para $\mathbf{D} = [[0,4, 0,2],[0,2, 0,3]]\text{ s}^{-1}$, $\mathbf{D}:\mathbf{D} = 0,16 + 0,09 + 2(0,04) = 0,33$, logo a norma é $0,574\text{ s}^{-1}$. Uma lei constitutiva pode depender de invariantes principais como o traço, o segundo invariante e o determinante de D sem referenciar eixos coordenados.

## Derivadas objetivas e tensão normal

Para um fluido viscoelástico, uma derivada temporal ingênua da tensão não é objetiva porque um observador em rotação adiciona um termo de rotação. A derivada convectada superior $\overset{\nabla}{\boldsymbol{\tau}} = D\boldsymbol{\tau}/Dt - (\nabla\mathbf{u})\boldsymbol{\tau} - \boldsymbol{\tau}(\nabla\mathbf{u})^T$ remove essa dependência. O modelo de Oldroyd-B com viscosidade $\mu$ e tempo de relaxação $\lambda$ prevê uma primeira diferença de tensões normais no cisalhamento estacionário,
$$N_1 = \sigma_{xx} - \sigma_{yy} = 2\mu\lambda\dot\gamma^2.$$
Para $\mu = 100\text{ mPa s}$, $\lambda = 0,5\text{ s}$ e $\dot\gamma = 2\text{ s}^{-1}$, $N_1 = 2(0,1)(0,5)(4) = 0,40\text{ Pa}$. Um fluido newtoniano com $\lambda = 0$ tem $N_1 = 0$ e não produz diferença de tensões normais no cisalhamento simples.

## Definições e equações governantes

As relações constitutivas fecham as leis de balanço ao especificar como a tensão responde às variáveis cinemáticas. O princípio da indiferença ao referencial material exige que, para qualquer rotação rígida dependente do tempo $\mathbf{x}^*(\mathbf{x},t) = \mathbf{Q}(t)\mathbf{x} + \mathbf{c}(t)$ com $\mathbf{Q}\mathbf{Q}^T = \mathbf{I}$, a lei constitutiva tenha a mesma forma em ambos os referenciais. Uma função constitutiva escalar $f$ deve satisfazer a objetividade; uma tensão de segunda ordem deve se transformar como $\boldsymbol{\sigma}^* = \mathbf{Q}\boldsymbol{\sigma}\mathbf{Q}^T$. O tensor taxa de deformação $\mathbf{D}$ se transforma como $\mathbf{Q}\mathbf{D}\mathbf{Q}^T$, enquanto o tensor de rotação $\mathbf{\Omega}$ se transforma com um termo de rotação extra $\dot{\mathbf{Q}}\mathbf{Q}^T$, de modo que uma lei constitutiva para a tensão pode depender de D, mas não de $\mathbf{\Omega}$, a menos que dependa da rotação apenas por meio de combinações objetivas. Para um fluido newtoniano isotrópico, a isotropia somada à linearidade em D força $\boldsymbol{\sigma} = -p\mathbf{I} + \lambda(\operatorname{tr}\mathbf{D})\mathbf{I} + 2\mu\mathbf{D}$ com viscosidade de cisalhamento $\mu$ e viscosidade volumétrica; para escoamento incompressível $\operatorname{tr}\mathbf{D} = 0$ e resta apenas $2\mu\mathbf{D}$. Modelos de ordem superior e viscoelásticos substituem a derivada material por derivadas convectadas objetivas, como a derivada convectada superior definida acima, o que leva a diferenças de tensões normais no cisalhamento.

## Dedução

Uma relação constitutiva deve ser construída a partir de tensores cinemáticos que se transformam homogeneamente sob mudanças de referencial. O gradiente de velocidade $\mathbf{L} = \mathbf{D} + \mathbf{\Omega}$ contém a rotação $\mathbf{\Omega}$, que não é objetiva: sob uma rotação dependente do tempo, ela adquire um termo extra $\dot{\mathbf{Q}}\mathbf{Q}^T$. Combinar L e L^T cancela esse termo, deixando o simétrico $\mathbf{D}$ objetivo. Para uma função tensorial isotrópica linear em D, os teoremas de representação fornecem $\sigma_{ij} = -p\delta_{ij} + c_1 D_{ij} + c_2 D_{kk}\delta_{ij}$; o coeficiente $2\mu$ da parte desviadora é a viscosidade de cisalhamento. No cisalhamento simples $u = \dot\gamma y$, $D_{xy} = \dot\gamma/2$, logo $\tau_{xy} = 2\mu D_{xy} = \mu\dot\gamma$. Aplicar a derivada ingênua $D\tau/Dt$ a um tensor de tensões constante no referencial material dá zero nesse referencial, mas um observador girando com o fluido calcularia uma derivada não nula a partir das componentes variáveis; subtrair os termos de rotação $\boldsymbol{\Omega}\boldsymbol{\tau} - \boldsymbol{\tau}\boldsymbol{\Omega}$ restaura a objetividade. Resolver a equação constitutiva de Oldroyd-B resultante no cisalhamento estacionário fornece $\tau_{xx} - \tau_{yy} = 2\mu\lambda\dot\gamma^2$.

## Exemplo resolvido

Um fluido newtoniano tem $\mu = 500\text{ mPa s}$ e gradientes de velocidade $\partial u/\partial y = 20\text{ s}^{-1}$ e $\partial v/\partial x = 10\text{ s}^{-1}$. Encontre sua tensão de cisalhamento e o invariante da norma de Frobenius para $\mathbf{D} = [[0,4,0,2],[0,2,0,3]]\text{ s}^{-1}$. Em seguida, encontre $N_1$ para Oldroyd-B com $\mu = 100\text{ mPa s}$, $\lambda = 0,5\text{ s}$ e $\dot\gamma = 2\text{ s}^{-1}$.
1. Tensão de cisalhamento: $\tau_{xy} = \mu(\partial_y u + \partial_x v) = 0,5(20+10) = 15,0\text{ Pa}$.
2. Norma: $\mathbf{D}:\mathbf{D} = 0,4^2 + 0,3^2 + 2(0,2)^2 = 0,33$, logo $\sqrt{\mathbf{D}:\mathbf{D}} = 0,574\text{ s}^{-1}$.
3. Diferença de tensões normais: $N_1 = 2\mu\lambda\dot\gamma^2 = 2(0,1)(0,5)(2^2) = 0,40\text{ Pa}$.
O resultado newtoniano depende apenas do gradiente de velocidade simétrico, enquanto a tensão normal de Oldroyd-B requer o tempo de relaxação e a taxa de cisalhamento ao quadrado.

## Contraexemplo

Um estudante gira rigidamente um fluido cisalhado e espera que a tensão de cisalhamento gire com ele. Para um fluido newtoniano, adicionar rotação de corpo rígido contribui apenas para a parte de rotação do gradiente de velocidade, enquanto D permanece inalterado no referencial em rotação; se o observador gira com o fluido, as componentes da tensão nesse referencial em rotação permanecem constantes porque o material é isotrópico e a tensão é objetiva. Uma lei constitutiva que dependesse diretamente do gradiente de velocidade antissimétrico preveria variações espúrias de tensão sob rotação, contradizendo a indiferença ao referencial. Este contraexemplo mostra por que uma relação ingênua como $\tau \propto \partial u/\partial y - \partial v/\partial x$ não pode descrever um fluido simples.

## Erro comum

Confundir o gradiente de velocidade com o tensor taxa de deformação é a principal fonte de modelos constitutivos não objetivos. Outro erro é supor que fluidos newtonianos têm diferença de tensões normais nula sob cisalhamento; no cisalhamento simples sem condição de contorno de tensão normal, as componentes normais podem incluir pressão isotrópica, mas as diferenças de tensões normais desviadoras se anulam para um fluido newtoniano. Por fim, esquecer o fator dois ao converter $D_{xy}$ para a taxa de cisalhamento de engenharia produz um erro de fator dois na viscosidade e na tensão.

## Conceitos relacionados

Esta aula se baseia em Balanço de momento angular e simetria das tensões e em Gradiente de velocidade, taxa de deformação e tensor de rotação. Ela fornece a base para as equações de Navier-Stokes, os modelos de fluidos não newtonianos e as leis constitutivas da elasticidade linear.
